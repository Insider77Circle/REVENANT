package build

// Promotion prepares a branch for the owner to merge. The server never commits
// into the main line and never writes into the live skills tree: it creates a
// worktree on loopc/promote-<slug>, adds skills/<slug>/ with the receipt
// reference, commits there, and returns the branch name.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ReceiptRef struct {
	ID          string
	ProposalID  string
	BenchmarkID string
	ApprovedBy  string
}

type Promotion struct {
	Branch      string `json:"branch"`
	Slug        string `json:"slug"`
	ReceiptID   string `json:"receipt_id"`
	BenchmarkID string `json:"benchmark_id,omitempty"`
	ProposalID  string `json:"proposal_id"`
}

// PreparePromotion stages one draft on a promotion branch. It refuses without a
// receipt, when the receipt belongs to another draft, when the branch or the
// live skill already exists, and when git is unavailable.
func PreparePromotion(repo, stagingRoot, id string, receipt ReceiptRef) (Promotion, error) {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return Promotion{}, errors.New("promotion requires a repository path")
	}
	if strings.TrimSpace(receipt.ID) == "" {
		return Promotion{}, errors.New("promotion requires a governor receipt")
	}
	if _, err := exec.LookPath("git"); err != nil {
		return Promotion{}, errors.New("promotion requires git")
	}
	draft, err := LoadStaged(stagingRoot, id)
	if err != nil {
		return Promotion{}, err
	}
	if receipt.ProposalID != draft.ProposalID {
		return Promotion{}, errors.New("receipt does not belong to this draft")
	}

	branch := "loopc/promote-" + draft.Slug
	exists, err := gitRefExists(repo, "refs/heads/"+branch)
	if err != nil {
		return Promotion{}, err
	}
	if exists {
		return Promotion{}, fmt.Errorf("branch %q already exists", branch)
	}
	tree, err := runGit(repo, "ls-tree", "--name-only", "HEAD", "--", "skills/"+draft.Slug)
	if err != nil {
		return Promotion{}, err
	}
	if strings.TrimSpace(tree) != "" {
		return Promotion{}, fmt.Errorf("skills/%s already exists on HEAD", draft.Slug)
	}

	worktree := filepath.Join(filepath.Dir(filepath.Clean(stagingRoot)), "promotions", draft.Slug)
	if _, err := os.Stat(worktree); err == nil {
		return Promotion{}, fmt.Errorf("promotion worktree %q already exists", worktree)
	}
	if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
		return Promotion{}, err
	}
	if _, err := runGit(repo, "worktree", "add", "-b", branch, worktree, "HEAD"); err != nil {
		return Promotion{}, err
	}
	cleanup := func() {
		_, _ = runGit(repo, "worktree", "remove", "--force", worktree)
		_, _ = runGit(repo, "branch", "-D", branch)
	}

	dest := filepath.Join(worktree, "skills", draft.Slug)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		cleanup()
		return Promotion{}, err
	}
	if err := os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte(draft.SkillMD), 0o644); err != nil {
		cleanup()
		return Promotion{}, err
	}
	reference := map[string]any{
		"slug": draft.Slug, "draft_id": draft.ID, "proposal_id": draft.ProposalID,
		"receipt_id": receipt.ID, "benchmark_id": receipt.BenchmarkID,
		"approved_by": receipt.ApprovedBy, "branch": branch,
	}
	payload, err := json.MarshalIndent(reference, "", "  ")
	if err != nil {
		cleanup()
		return Promotion{}, err
	}
	if err := os.WriteFile(filepath.Join(dest, "promotion.json"), append(payload, '\n'), 0o644); err != nil {
		cleanup()
		return Promotion{}, err
	}
	if _, err := runGit(worktree, "add", "--", "skills/"+draft.Slug); err != nil {
		cleanup()
		return Promotion{}, err
	}
	if _, err := runGit(worktree,
		"-c", "user.name=ARTEX Loop C Builder",
		"-c", "user.email=loopc@localhost",
		"commit", "-m", "loopc: promote "+draft.Slug); err != nil {
		cleanup()
		return Promotion{}, err
	}
	return Promotion{
		Branch: branch, Slug: draft.Slug, ReceiptID: receipt.ID,
		BenchmarkID: receipt.BenchmarkID, ProposalID: draft.ProposalID,
	}, nil
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func gitRefExists(repo, ref string) (bool, error) {
	cmd := exec.Command("git", "-C", repo, "show-ref", "--verify", "--quiet", ref)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("git show-ref %s: %w", ref, err)
}
