// Command revenant exposes the Loop C runtime: registry, scout, bench, governor.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Autumn-27/artex/loopc/bench"
	"github.com/Autumn-27/artex/loopc/build"
	"github.com/Autumn-27/artex/loopc/capsule"
	"github.com/Autumn-27/artex/loopc/extract"
	"github.com/Autumn-27/artex/loopc/governor"
	"github.com/Autumn-27/artex/loopc/ingest"
	"github.com/Autumn-27/artex/loopc/scout"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "registry":
		registryCmd(os.Args[2:])
	case "scout":
		scoutCmd(os.Args[2:])
	case "bench":
		benchCmd(os.Args[2:])
	case "governor":
		governorCmd(os.Args[2:])
	case "ingest":
		ingestCmd(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `revenant - Loop C runtime (RSI.md)

  revenant registry add|list|verify --registry PATH [...]
  revenant scout      --baseline DIR --fork DIR --out FILE
  revenant bench      --baseline RUN.json --candidate RUN.json [--tolerance 0]
  revenant governor   --proposal P.json --bench RESULT.json [--approval A.json]
                      [--enabled] [--ledger PATH] [--max-edits 3] [--round 0]`)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func printJSON(v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fail(err)
	}
	fmt.Println(string(data))
}

func registryCmd(args []string) {
	if len(args) == 0 {
		fail(fmt.Errorf("registry needs add, list or verify"))
	}
	switch args[0] {
	case "add":
		set := flag.NewFlagSet("registry add", flag.ExitOnError)
		path := set.String("registry", "registry.jsonl", "registry path")
		kind := set.String("kind", "technique", "technique or lesson")
		title := set.String("title", "", "short title")
		behavior := set.String("behavior", "", "plain-language behavior")
		repo := set.String("repo", "", "source repository")
		commit := set.String("commit", "", "source commit")
		confidence := set.Float64("confidence", 0.5, "0..1")
		_ = set.Parse(args[1:])
		registry, err := capsule.Open(*path)
		if err != nil {
			fail(err)
		}
		c, err := capsule.New(*kind, *title, *behavior, capsule.Source{Repo: *repo, Commit: *commit}, *confidence, nil)
		if err != nil {
			fail(err)
		}
		stored, err := registry.Append(c)
		if err != nil {
			fail(err)
		}
		printJSON(stored)
	case "list":
		set := flag.NewFlagSet("registry list", flag.ExitOnError)
		path := set.String("registry", "registry.jsonl", "registry path")
		_ = set.Parse(args[1:])
		registry, err := capsule.Open(*path)
		if err != nil {
			fail(err)
		}
		records, err := registry.Records()
		if err != nil {
			fail(err)
		}
		printJSON(records)
	case "verify":
		set := flag.NewFlagSet("registry verify", flag.ExitOnError)
		path := set.String("registry", "registry.jsonl", "registry path")
		_ = set.Parse(args[1:])
		registry, err := capsule.Open(*path)
		if err != nil {
			fail(err)
		}
		if err := registry.Verify(); err != nil {
			fail(err)
		}
		fmt.Println("registry ok")
	case "import":
		registryImport(args[1:])
	default:
		fail(fmt.Errorf("unknown registry subcommand %q", args[0]))
	}
}

func scoutCmd(args []string) {
	set := flag.NewFlagSet("scout", flag.ExitOnError)
	baseline := set.String("baseline", "", "baseline tree")
	fork := set.String("fork", "", "fork tree")
	out := set.String("out", "", "write result JSON here")
	_ = set.Parse(args)
	result, err := scout.Diff(*baseline, *fork)
	if err != nil {
		fail(err)
	}
	if *out != "" {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(*out, append(data, '\n'), 0o644); err != nil {
			fail(err)
		}
	}
	fmt.Printf("deltas=%d candidates=%d ignored_immutable=%d ignored_other=%d\n",
		len(result.Deltas), len(result.Candidates), result.IgnoredImmutable, result.IgnoredOther)
}

func benchCmd(args []string) {
	set := flag.NewFlagSet("bench", flag.ExitOnError)
	basePath := set.String("baseline", "", "baseline run JSON")
	candPath := set.String("candidate", "", "candidate run JSON")
	tolerance := set.Float64("tolerance", 0, "allowed per-module dip")
	requirePass := set.Bool("require-pass", false, "exit 1 when the comparison fails")
	_ = set.Parse(args)

	var baseRun, candRun bench.Run
	load(*basePath, &baseRun)
	load(*candPath, &candRun)
	result, err := bench.Compare(baseRun, candRun, *tolerance)
	if err != nil {
		fail(err)
	}
	printJSON(result)
	if *requirePass && !result.Passed {
		os.Exit(1)
	}
}

func governorCmd(args []string) {
	set := flag.NewFlagSet("governor", flag.ExitOnError)
	proposalPath := set.String("proposal", "", "proposal JSON")
	benchPath := set.String("bench", "", "bench result JSON")
	approvalPath := set.String("approval", "", "approval JSON (optional)")
	enabled := set.Bool("enabled", false, "feature flag (default off)")
	ledger := set.String("ledger", "", "receipt ledger path")
	maxEdits := set.Int("max-edits", 3, "edit budget per round")
	round := set.Int("round", 0, "annealing round")
	requireAdopt := set.Bool("require-adopt", false, "exit 1 unless adopted")
	_ = set.Parse(args)

	var proposal governor.Proposal
	load(*proposalPath, &proposal)
	var evidence bench.Result
	load(*benchPath, &evidence)
	var approval *governor.Approval
	if *approvalPath != "" {
		approval = &governor.Approval{}
		load(*approvalPath, approval)
	}

	gate, err := governor.New(governor.Config{
		Enabled: *enabled, MaxEditsPerRound: *maxEdits, Round: *round,
	}, *ledger)
	if err != nil {
		fail(err)
	}
	receipt, err := gate.Review(proposal, &evidence, approval)
	if err != nil {
		fail(err)
	}
	printJSON(receipt)
	if *requireAdopt && receipt.Decision != governor.DecisionAdopted {
		os.Exit(1)
	}
}

func load(path string, into any) {
	data, err := os.ReadFile(path)
	if err != nil {
		fail(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		fail(fmt.Errorf("%s: %w", path, err))
	}
}

// registryImport maps the Phase 1 techniques export onto capsules.
// confidence high=0.9, medium=0.6, low=0.3; evidence carries fidelity,
// learned date, original id and category so provenance survives the move.
type techniqueRecord struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	SourceRepo string `json:"source_repo"`
	SourceURL  string `json:"source_url"`
	Learned    string `json:"learned"`
	Behavior   string `json:"behavior"`
	Evidence   string `json:"evidence"`
	Confidence string `json:"confidence"`
	Fidelity   string `json:"fidelity"`
	Status     string `json:"status"`
}

func mapConfidence(value string) float64 {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "high":
		return 0.9
	case "medium":
		return 0.6
	case "low":
		return 0.3
	}
	return 0.3
}

func registryImport(args []string) {
	set := flag.NewFlagSet("registry import", flag.ExitOnError)
	in := set.String("in", "", "techniques JSONL export")
	path := set.String("registry", "registry.jsonl", "registry path")
	_ = set.Parse(args)
	if strings.TrimSpace(*in) == "" {
		fail(errors.New("--in is required"))
	}
	file, err := os.Open(*in)
	if err != nil {
		fail(err)
	}
	defer file.Close()
	registry, err := capsule.Open(*path)
	if err != nil {
		fail(err)
	}

	added, duplicates, failed := 0, 0, 0
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var record techniqueRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "skip record: %v\n", err)
			continue
		}
		evidence := []string{
			record.Evidence,
			"fidelity: " + record.Fidelity,
			"learned: " + record.Learned,
			"source-id: " + record.ID,
			"category: " + record.Category,
		}
		source := capsule.Source{Repo: record.SourceRepo, URL: record.SourceURL, ObservedAt: record.Learned}
		c, err := capsule.New("technique", record.Name, record.Behavior, source, mapConfidence(record.Confidence), evidence)
		if err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "skip record %s: %v\n", record.ID, err)
			continue
		}
		if _, err := registry.Append(c); err != nil {
			if errors.Is(err, capsule.ErrDuplicate) {
				duplicates++
				continue
			}
			failed++
			fmt.Fprintf(os.Stderr, "skip record %s: %v\n", record.ID, err)
			continue
		}
		added++
	}
	if err := scanner.Err(); err != nil {
		fail(err)
	}
	printJSON(map[string]any{
		"input": *in, "registry": *path, "added": added,
		"duplicates": duplicates, "failed": failed,
	})
}

// ingestCmd fetches one pinned GitHub archive and reports what it would store.
// Network access requires ARTEX_LOOPC_INGEST=on, matching the server.
func ingestCmd(args []string) {
	enabled := strings.ToLower(strings.TrimSpace(os.Getenv("ARTEX_LOOPC_INGEST")))
	if enabled != "1" && enabled != "true" && enabled != "on" && enabled != "yes" {
		fail(errors.New("set ARTEX_LOOPC_INGEST=on to enable network ingest"))
	}
	set := flag.NewFlagSet("ingest", flag.ExitOnError)
	repo := set.String("repo", "", "owner/name")
	commit := set.String("commit", "", "full 40-character sha")
	name := set.String("name", "", "source label")
	out := set.String("out", "", "write the manifest JSON here")
	draft := set.Bool("draft", false, "build and stage a skill draft for every unit")
	staging := set.String("staging", "", "staging root for drafts (requires --draft)")
	skills := set.String("skills", "", "live skills tree for duplicate-name checks (requires --draft)")
	_ = set.Parse(args)
	if *draft && (strings.TrimSpace(*staging) == "" || strings.TrimSpace(*skills) == "") {
		fail(errors.New("--draft requires --staging and --skills"))
	}
	if strings.TrimSpace(*name) == "" {
		*name = *repo
	}
	source := ingest.GitHubSource{
		Name: *name, Repo: *repo, Commit: *commit,
		BaseURL: strings.TrimSpace(os.Getenv("ARTEX_LOOPC_CODELOAD")),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	result, err := source.Fetch(ctx, ingest.DefaultLimits())
	if err != nil {
		fail(err)
	}
	units, err := (extract.Structural{}).Extract(ctx, result)
	if err != nil {
		fail(err)
	}
	drafted := 0
	var draftFailures []string
	if *draft {
		builder := build.Builder{SkillDir: strings.TrimSpace(*skills)}
		texts := make(map[string]string, len(result.Artifacts))
		for _, artifact := range result.Artifacts {
			texts[artifact.Path] = artifact.Text
		}
		stagingRoot := strings.TrimSpace(*staging)
		for _, unit := range units {
			path := ""
			if len(unit.Artifacts) > 0 {
				path = unit.Artifacts[0]
			}
			d, err := builder.Build(unit, build.Source{
				Repo: result.Repo, Commit: result.Commit, Path: path,
				License: result.License, Text: texts[path],
			})
			if err != nil {
				draftFailures = append(draftFailures, unit.ID+": "+err.Error())
				continue
			}
			if _, err := build.WriteStaged(stagingRoot, d); err != nil {
				draftFailures = append(draftFailures, unit.ID+": "+err.Error())
				continue
			}
			drafted++
		}
	}
	redacted := 0
	for _, artifact := range result.Artifacts {
		if artifact.Excerpt == "[redacted]" {
			redacted++
		}
	}
	if *out != "" {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(*out, append(data, '\n'), 0o644); err != nil {
			fail(err)
		}
	}
	summary := map[string]any{
		"repo": result.Repo, "commit": result.Commit, "license": result.License,
		"files": len(result.Artifacts), "skipped": len(result.Skipped),
		"bytes": result.Bytes, "units": len(units), "redacted_excerpts": redacted,
	}
	if *draft {
		summary["drafted"] = drafted
		summary["draft_failures"] = draftFailures
	}
	printJSON(summary)
}
