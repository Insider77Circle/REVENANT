package server

// Loop C (REVENANT) HTTP surface. The runtime is deliberately small and
// file-backed: a capsule registry and a receipt ledger, both hash-chained.
// Nothing here executes fork code or edits a prompt; adoption only produces a
// receipt, and the feature flag gates every review.

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/Autumn-27/artex/config"
	"github.com/Autumn-27/artex/loopc/bench"
	"github.com/Autumn-27/artex/loopc/capsule"
	"github.com/Autumn-27/artex/loopc/governor"
	"github.com/Autumn-27/artex/loopc/scout"
)

type loopcRuntime struct {
	enabled   bool
	chainOK   bool
	chainErr  string
	dataDir   string
	scoutRoot string
	maxEdits  int
	round     int
	registry  *capsule.Registry
	gate      *governor.Gate
}

var (
	loopcOnce    sync.Once
	loopcRT      *loopcRuntime
	loopcInitErr error
)

func loopcEnvBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

func loopcEnvInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func getLoopC() (*loopcRuntime, error) {
	loopcOnce.Do(func() {
		dir := strings.TrimSpace(os.Getenv("ARTEX_LOOPC_DIR"))
		if dir == "" {
			dir = filepath.Join(config.BaseDir(), "data", "loopc")
		}
		registry, err := capsule.Open(filepath.Join(dir, "registry.jsonl"))
		if err != nil {
			loopcInitErr = err
			return
		}
		cfg := governor.Config{
			Enabled:          loopcEnvBool("ARTEX_LOOPC"),
			MaxEditsPerRound: loopcEnvInt("ARTEX_LOOPC_MAX_EDITS", 3),
			Round:            loopcEnvInt("ARTEX_LOOPC_ROUND", 0),
		}
		gate, err := governor.New(cfg, filepath.Join(dir, "receipts.jsonl"))
		if err != nil {
			loopcInitErr = err
			return
		}
		chainOK, chainErr := true, ""
		if err := registry.Verify(); err != nil {
			chainOK = false
			chainErr = "registry: " + err.Error()
			log.Printf("loopc: registry chain verification FAILED: %v", err)
		}
		if err := gate.VerifyLedger(); err != nil {
			chainOK = false
			if chainErr != "" {
				chainErr += "; "
			}
			chainErr += "receipts: " + err.Error()
			log.Printf("loopc: receipt chain verification FAILED: %v", err)
		}
		if chainOK {
			log.Printf("loopc: chain verification ok (enabled=%v)", cfg.Enabled)
		}
		loopcRT = &loopcRuntime{
			enabled:   cfg.Enabled,
			chainOK:   chainOK,
			chainErr:  chainErr,
			dataDir:   dir,
			scoutRoot: strings.TrimSpace(os.Getenv("ARTEX_LOOPC_SCOUT_ROOT")),
			maxEdits:  cfg.MaxEditsPerRound,
			round:     cfg.Round,
			registry:  registry,
			gate:      gate,
		}
	})
	return loopcRT, loopcInitErr
}

func (s *Server) registerLoopCRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/loopc/status", s.loopcStatus)
	mux.HandleFunc("GET /api/loopc/capsules", s.loopcListCapsules)
	mux.HandleFunc("POST /api/loopc/capsules", s.loopcAddCapsule)
	mux.HandleFunc("GET /api/loopc/receipts", s.loopcListReceipts)
	mux.HandleFunc("POST /api/loopc/review", s.loopcReview)
	mux.HandleFunc("POST /api/loopc/scout", s.loopcScout)
	mux.HandleFunc("GET /api/loopc/verify", s.loopcVerify)
	mux.HandleFunc("POST /api/loopc/ingest", s.loopcIngest)
	mux.HandleFunc("GET /api/loopc/jobs/{id}", s.loopcJobStatus)
	mux.HandleFunc("GET /api/loopc/units", s.loopcUnits)
	mux.HandleFunc("GET /api/loopc/drafts", s.loopcListDrafts)
	mux.HandleFunc("POST /api/loopc/drafts", s.loopcDraftAfterIngest)
	mux.HandleFunc("GET /api/loopc/drafts/{id}", s.loopcGetDraft)
	mux.HandleFunc("DELETE /api/loopc/drafts/{id}", s.loopcDeleteDraft)
	mux.HandleFunc("POST /api/loopc/drafts/{id}/promote", s.loopcPromoteDraft)
}

func (s *Server) loopcStatus(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	records, err := rt.registry.Records()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	receipts, err := rt.gate.History()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"enabled":          rt.enabled,
		"data_dir":         rt.dataDir,
		"capsules":         len(records),
		"receipts":         len(receipts),
		"edits_this_round": rt.gate.EditsThisRound(),
		"budget":           rt.gate.Config.AnnealedBudget(),
		"round":            rt.round,
		"scout_root":       rt.scoutRoot,
		"chain_ok":         rt.chainOK,
		"chain_error":      rt.chainErr,
		"owner_required":   rt.enabled && strings.TrimSpace(os.Getenv("ARTEX_LOOPC_OWNER")) == "",
	})
}

func (s *Server) loopcListCapsules(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	records, err := rt.registry.Records()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if records == nil {
		records = []capsule.Capsule{}
	}
	writeJSON(w, 200, records)
}

func (s *Server) loopcAddCapsule(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var req struct {
		Kind       string   `json:"kind"`
		Title      string   `json:"title"`
		Behavior   string   `json:"behavior"`
		Repo       string   `json:"repo"`
		Commit     string   `json:"commit"`
		Confidence float64  `json:"confidence"`
		Evidence   []string `json:"evidence"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if !rt.chainOK {
		writeErr(w, 409, "registry chain is broken; refusing to append: "+rt.chainErr)
		return
	}
	c, err := capsule.New(req.Kind, req.Title, req.Behavior,
		capsule.Source{Repo: req.Repo, Commit: req.Commit}, req.Confidence, req.Evidence)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	stored, err := rt.registry.Append(c)
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	log.Printf("loopc: capsule appended id=%s title=%q", stored.ID, stored.Title)
	writeJSON(w, 201, stored)
}

func (s *Server) loopcListReceipts(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	receipts, err := rt.gate.History()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if receipts == nil {
		receipts = []governor.Receipt{}
	}
	writeJSON(w, 200, receipts)
}

func (s *Server) loopcReview(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var req struct {
		Proposal governor.Proposal  `json:"proposal"`
		Evidence *bench.Result      `json:"bench"`
		Approval *governor.Approval `json:"approval"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if rt.enabled && strings.TrimSpace(os.Getenv("ARTEX_LOOPC_OWNER")) == "" {
		writeErr(w, 403, "ARTEX_LOOPC_OWNER is required when the loop is enabled")
		return
	}
	if !rt.chainOK {
		writeErr(w, 409, "chain verification failed; refusing review: "+rt.chainErr)
		return
	}
	if req.Approval == nil || strings.TrimSpace(req.Approval.Owner) == "" {
		writeErr(w, 400, "owner approval required")
		return
	}
	if expected := strings.TrimSpace(os.Getenv("ARTEX_LOOPC_OWNER")); expected != "" && !strings.EqualFold(expected, req.Approval.Owner) {
		writeErr(w, 403, "approval owner does not match ARTEX_LOOPC_OWNER")
		return
	}
	receipt, err := rt.gate.Review(req.Proposal, req.Evidence, req.Approval)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	log.Printf("loopc: review proposal=%s decision=%s reasons=%v", receipt.ProposalID, receipt.Decision, receipt.Reasons)
	writeJSON(w, 200, receipt)
}

func (s *Server) loopcScout(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var req struct {
		Baseline string `json:"baseline"`
		Fork     string `json:"fork"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	baseline, err := resolveUnder(rt.scoutRoot, req.Baseline)
	if err != nil {
		writeErr(w, 403, err.Error())
		return
	}
	fork, err := resolveUnder(rt.scoutRoot, req.Fork)
	if err != nil {
		writeErr(w, 403, err.Error())
		return
	}
	result, err := scout.Diff(baseline, fork)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) loopcVerify(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := rt.registry.Verify(); err != nil {
		writeErr(w, 409, "registry: "+err.Error())
		return
	}
	if err := rt.gate.VerifyLedger(); err != nil {
		writeErr(w, 409, "ledger: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// resolveUnder confines scout input to the configured root so the endpoint can
// never read an arbitrary path on the host.
func resolveUnder(root, candidate string) (string, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return "", errors.New("scout root is not configured (ARTEX_LOOPC_SCOUT_ROOT)")
	}
	if strings.TrimSpace(candidate) == "" {
		return "", errors.New("baseline and fork are required")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absRoot, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("path is outside the configured scout root")
	}
	return abs, nil
}
