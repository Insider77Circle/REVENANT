// Package governor is the adoption gate. It proposes nothing and executes
// nothing; it only decides, and records the decision in a hash-chained ledger.
package governor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/loopc/bench"
)

type Surface string

const (
	SurfacePromptBody      Surface = "prompt_body"
	SurfaceSkillMarkdown   Surface = "skill_markdown"
	SurfaceToolDescription Surface = "tool_description"
)

func IsEditable(s Surface) bool {
	switch s {
	case SurfacePromptBody, SurfaceSkillMarkdown, SurfaceToolDescription:
		return true
	}
	return false
}

type Config struct {
	Enabled          bool `json:"enabled"`
	MaxEditsPerRound int  `json:"max_edits_per_round"`
	Round            int  `json:"round"`
}

func DefaultConfig() Config {
	return Config{Enabled: false, MaxEditsPerRound: 3, Round: 0}
}

// AnnealedBudget halves the edit budget each round and never drops below 1.
func (c Config) AnnealedBudget() int {
	if c.MaxEditsPerRound <= 0 {
		return 0
	}
	budget := c.MaxEditsPerRound
	for i := 0; i < c.Round; i++ {
		budget /= 2
		if budget < 1 {
			return 1
		}
	}
	return budget
}

type Proposal struct {
	ID          string  `json:"id"`
	CapsuleID   string  `json:"capsule_id"`
	CapsuleHash string  `json:"capsule_hash"`
	Surface     Surface `json:"surface"`
	Module      string  `json:"module"`
	Summary     string  `json:"summary"`
	Diff        string  `json:"diff"`
	RollbackRef string  `json:"rollback_ref"`
	Proposer    string  `json:"proposer"`
}

type Approval struct {
	Owner      string `json:"owner"`
	Note       string `json:"note,omitempty"`
	ApprovedAt string `json:"approved_at,omitempty"`
}

type Decision string

const (
	DecisionAdopted  Decision = "adopted"
	DecisionRejected Decision = "rejected"
)

type Receipt struct {
	ID          string   `json:"id"`
	ProposalID  string   `json:"proposal_id"`
	CapsuleID   string   `json:"capsule_id"`
	CapsuleHash string   `json:"capsule_hash"`
	Decision    Decision `json:"decision"`
	Reasons     []string `json:"reasons,omitempty"`
	BenchmarkID string   `json:"benchmark_id,omitempty"`
	ApprovedBy  string   `json:"approved_by,omitempty"`
	RollbackRef string   `json:"rollback_ref,omitempty"`
	At          string   `json:"at"`
	PrevHash    string   `json:"prev_hash"`
	Hash        string   `json:"hash"`
}

func (r Receipt) signingBytes() ([]byte, error) {
	clone := r
	clone.Hash = ""
	return json.Marshal(clone)
}

func (r *Receipt) Seal() error {
	payload, err := r.signingBytes()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	r.Hash = hex.EncodeToString(sum[:])
	return nil
}

func (r Receipt) HashOK() bool {
	clone := r
	if err := clone.Seal(); err != nil {
		return false
	}
	return clone.Hash == r.Hash
}

type Gate struct {
	mu         sync.Mutex
	Config     Config
	LedgerPath string
	edits      int
}

func New(cfg Config, ledgerPath string) (*Gate, error) {
	if cfg.MaxEditsPerRound < 0 {
		return nil, errors.New("max edits per round must be >= 0")
	}
	if ledgerPath != "" {
		if dir := filepath.Dir(ledgerPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, err
			}
		}
		f, err := os.OpenFile(ledgerPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, err
		}
		f.Close()
	}
	return &Gate{Config: cfg, LedgerPath: ledgerPath}, nil
}

func (g *Gate) EditsThisRound() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.edits
}

func (g *Gate) NewRound() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.edits = 0
}

// Review applies every RSI.md invariant and records the outcome.
// A rejection is a normal outcome; an error means the gate could not decide.
func (g *Gate) Review(p Proposal, evidence *bench.Result, approval *Approval) (Receipt, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	reasons := make([]string, 0, 8)

	if !g.Config.Enabled {
		reasons = append(reasons, "flag is disabled")
	}
	if !IsEditable(p.Surface) {
		reasons = append(reasons, fmt.Sprintf("surface %q is immutable", p.Surface))
	}
	if p.Module == "" {
		reasons = append(reasons, "module is required for attribution")
	}
	if budget := g.Config.AnnealedBudget(); g.edits >= budget {
		reasons = append(reasons, fmt.Sprintf("edit budget exhausted (%d/%d this round)", g.edits, budget))
	}
	if p.ID == "" || p.CapsuleID == "" {
		reasons = append(reasons, "proposal and capsule ids are required")
	}
	if p.CapsuleHash == "" {
		reasons = append(reasons, "capsule hash is required")
	}
	if p.RollbackRef == "" {
		reasons = append(reasons, "no rollback path")
	}

	if evidence == nil {
		reasons = append(reasons, "no benchmark evidence")
	} else {
		if !evidence.HeldOut {
			reasons = append(reasons, "benchmark task set is not held-out")
		}
		if !evidence.Passed {
			reasons = append(reasons, "benchmark did not pass")
		}
		if len(evidence.Regressions) > 0 {
			reasons = append(reasons, "benchmark regressions: "+strings.Join(evidence.Regressions, ", "))
		}
	}

	if approval == nil || strings.TrimSpace(approval.Owner) == "" {
		reasons = append(reasons, "owner approval missing")
	} else if strings.EqualFold(strings.TrimSpace(approval.Owner), strings.TrimSpace(p.Proposer)) {
		reasons = append(reasons, "self-approval refused")
	}

	receipt := Receipt{
		ProposalID:  p.ID,
		CapsuleID:   p.CapsuleID,
		CapsuleHash: p.CapsuleHash,
		Decision:    DecisionAdopted,
		Reasons:     reasons,
		RollbackRef: p.RollbackRef,
	}
	if evidence != nil {
		receipt.BenchmarkID = evidence.TaskSetID
	}
	if approval != nil {
		receipt.ApprovedBy = approval.Owner
	}
	if len(reasons) > 0 {
		receipt.Decision = DecisionRejected
	}

	history, err := g.historyLocked()
	if err != nil {
		return Receipt{}, err
	}
	if len(history) > 0 {
		receipt.PrevHash = history[len(history)-1].Hash
	}
	receipt.At = time.Now().UTC().Format(time.RFC3339)
	receipt.ID = receiptID(p.ID, receipt.Decision, receipt.PrevHash)
	if err := receipt.Seal(); err != nil {
		return Receipt{}, err
	}
	if err := g.appendReceipt(receipt); err != nil {
		return Receipt{}, err
	}
	if receipt.Decision == DecisionAdopted {
		g.edits++
	}
	return receipt, nil
}

func receiptID(proposalID string, decision Decision, prev string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{proposalID, string(decision), prev}, "|")))
	return hex.EncodeToString(sum[:])[:16]
}

func (g *Gate) appendReceipt(r Receipt) error {
	if g.LedgerPath == "" {
		return nil
	}
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(g.LedgerPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}

func (g *Gate) History() ([]Receipt, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.historyLocked()
}

// historyLocked assumes the caller holds g.mu.
func (g *Gate) historyLocked() ([]Receipt, error) {
	if g.LedgerPath == "" {
		return nil, nil
	}
	data, err := os.ReadFile(g.LedgerPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Receipt
	for i, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var r Receipt
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out = append(out, r)
	}
	return out, nil
}

func (g *Gate) VerifyLedger() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	history, err := g.historyLocked()
	if err != nil {
		return err
	}
	prev := ""
	for i, r := range history {
		if r.PrevHash != prev {
			return fmt.Errorf("receipt %d: prev_hash mismatch", i+1)
		}
		if !r.HashOK() {
			return fmt.Errorf("receipt %d: hash mismatch (tampered)", i+1)
		}
		prev = r.Hash
	}
	return nil
}
