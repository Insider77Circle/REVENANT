package server

// Loop C drafting surface. Drafts live under <ARTEX_LOOPC_DIR>/staged/<slug>/;
// nothing here writes into the live skills tree. Promotion prepares a branch
// from an adopted governor receipt and leaves the merge to the owner.

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Autumn-27/artex/loopc/build"
	"github.com/Autumn-27/artex/loopc/governor"
)

func loopcStagingRoot(rt *loopcRuntime) string {
	return filepath.Join(rt.dataDir, "staged")
}

func (s *Server) loopcListDrafts(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	drafts, err := build.ListStaged(loopcStagingRoot(rt))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if drafts == nil {
		drafts = []build.Draft{}
	}
	writeJSON(w, 200, drafts)
}

// loopcDraftAfterIngest refuses post-hoc drafting: the overlap and secret
// checks need the source text, which is deliberately not persisted. Drafting
// happens inside the ingest job when the request carries draft:true.
func (s *Server) loopcDraftAfterIngest(w http.ResponseWriter, r *http.Request) {
	writeErr(w, 400, "drafting runs inside ingest with draft:true while the source text is in memory; stored units cannot be drafted because source text is not persisted")
}

func (s *Server) loopcGetDraft(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	draft, err := build.LoadStaged(loopcStagingRoot(rt), strings.TrimSpace(r.PathValue("id")))
	if err != nil {
		if errors.Is(err, build.ErrDraftNotFound) {
			writeErr(w, 404, "draft not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"draft": draft, "skill_markdown": draft.SkillMD})
}

func (s *Server) loopcDeleteDraft(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if err := build.RemoveStaged(loopcStagingRoot(rt), id); err != nil {
		if errors.Is(err, build.ErrDraftNotFound) {
			writeErr(w, 404, "draft not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"removed": id})
}

func (s *Server) loopcPromoteDraft(w http.ResponseWriter, r *http.Request) {
	rt, err := getLoopC()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if !rt.chainOK {
		writeErr(w, 409, "chain verification failed; refusing promotion: "+rt.chainErr)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	draft, err := build.LoadStaged(loopcStagingRoot(rt), id)
	if err != nil {
		if errors.Is(err, build.ErrDraftNotFound) {
			writeErr(w, 404, "draft not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}

	history, err := rt.gate.History()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var receipt *governor.Receipt
	for i := range history {
		if history[i].Decision == governor.DecisionAdopted && history[i].ProposalID == draft.ProposalID {
			receipt = &history[i]
			break
		}
	}
	if receipt == nil {
		writeErr(w, 409, "promotion refused: no adopted governor receipt for this draft (benchmark evidence and owner approval are required)")
		return
	}

	repo := strings.TrimSpace(os.Getenv("ARTEX_LOOPC_REPO"))
	if repo == "" {
		writeErr(w, 409, "promotion requires ARTEX_LOOPC_REPO to name the repository that will hold the branch")
		return
	}
	promotion, err := build.PreparePromotion(repo, loopcStagingRoot(rt), draft.ID, build.ReceiptRef{
		ID: receipt.ID, ProposalID: receipt.ProposalID,
		BenchmarkID: receipt.BenchmarkID, ApprovedBy: receipt.ApprovedBy,
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	log.Printf("loopc: promotion branch prepared slug=%s branch=%s receipt=%s", promotion.Slug, promotion.Branch, promotion.ReceiptID)
	writeJSON(w, 201, promotion)
}
