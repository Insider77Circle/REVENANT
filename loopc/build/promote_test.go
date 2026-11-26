package build

import (
	"os/exec"
	"strings"
	"testing"
)

func gitForTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initTestRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	repo := t.TempDir()
	cmd := exec.Command("git", "-C", repo, "init")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	gitForTest(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.test",
		"commit", "--allow-empty", "-m", "init")
	return repo
}

func receiptFor(draft Draft) ReceiptRef {
	return ReceiptRef{
		ID: "receipt-1", ProposalID: draft.ProposalID,
		BenchmarkID: "heldout-1", ApprovedBy: "owner:darell",
	}
}

func TestPreparePromotionCreatesBranchAndLeavesMainAlone(t *testing.T) {
	repo := initTestRepo(t)
	stagingRoot, draft := stagedFixture(t)
	promotion, err := PreparePromotion(repo, stagingRoot, draft.ID, receiptFor(draft))
	if err != nil {
		t.Fatal(err)
	}
	wantBranch := "loopc/promote-" + draft.Slug
	if promotion.Branch != wantBranch {
		t.Fatalf("branch = %q, want %q", promotion.Branch, wantBranch)
	}

	body := gitForTest(t, repo, "show", wantBranch+":skills/"+draft.Slug+"/SKILL.md")
	if strings.TrimSpace(body) != strings.TrimSpace(draft.SkillMD) {
		t.Fatal("promotion branch does not carry the staged SKILL.md")
	}
	reference := gitForTest(t, repo, "show", wantBranch+":skills/"+draft.Slug+"/promotion.json")
	if !strings.Contains(reference, "receipt-1") || !strings.Contains(reference, draft.ProposalID) {
		t.Fatalf("promotion reference = %s", reference)
	}
	if tree := gitForTest(t, repo, "ls-tree", "--name-only", "HEAD", "--", "skills/"+draft.Slug); tree != "" {
		t.Fatalf("main HEAD already contains %q", tree)
	}
	if _, err := LoadStaged(stagingRoot, draft.ID); err != nil {
		t.Fatalf("promotion disturbed staging: %v", err)
	}
}

func TestPreparePromotionRejectsReceiptFromAnotherDraft(t *testing.T) {
	repo := initTestRepo(t)
	stagingRoot, draft := stagedFixture(t)
	receipt := receiptFor(draft)
	receipt.ProposalID = "draft-other"
	_, err := PreparePromotion(repo, stagingRoot, draft.ID, receipt)
	if err == nil || !strings.Contains(err.Error(), "does not belong") {
		t.Fatalf("err = %v", err)
	}
}

func TestPreparePromotionRequiresReceipt(t *testing.T) {
	repo := initTestRepo(t)
	stagingRoot, draft := stagedFixture(t)
	if _, err := PreparePromotion(repo, stagingRoot, draft.ID, ReceiptRef{}); err == nil {
		t.Fatal("promotion without a receipt was accepted")
	}
}

func TestPreparePromotionRefusesExistingBranch(t *testing.T) {
	repo := initTestRepo(t)
	stagingRoot, draft := stagedFixture(t)
	gitForTest(t, repo, "branch", "loopc/promote-"+draft.Slug)
	if _, err := PreparePromotion(repo, stagingRoot, draft.ID, receiptFor(draft)); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err = %v", err)
	}
}

func TestPreparePromotionRefusesMissingDraft(t *testing.T) {
	repo := initTestRepo(t)
	if _, err := PreparePromotion(repo, t.TempDir(), "draft-missing", ReceiptRef{ID: "r", ProposalID: "p"}); err == nil {
		t.Fatal("promotion of a missing draft was accepted")
	}
}
