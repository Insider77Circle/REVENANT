// Package extract turns ingested artifacts into technique units. The structural
// extractor reads headings and symbols only; it never copies body text.
package extract

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Autumn-27/artex/loopc/ingest"
)

type Unit struct {
	ID          string   `json:"id"`
	Source      string   `json:"source"`
	Title       string   `json:"title"`
	Behavior    string   `json:"behavior"`
	Category    string   `json:"category"`
	Artifacts   []string `json:"artifacts"`
	Headings    []string `json:"headings,omitempty"`
	Symbols     []string `json:"symbols,omitempty"`
	Confidence  float64  `json:"confidence"`
	ExtractedBy string   `json:"extracted_by"`
}

type Extractor interface {
	Name() string
	Extract(ctx context.Context, result ingest.Result) ([]Unit, error)
}

type Structural struct{}

func (Structural) Name() string { return "structural" }

var headingPattern = regexp.MustCompile(`(?m)^(#{1,3})[ \t]+(.+?)[ \t]*$`)

var symbolPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?m)^func\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)`),
	regexp.MustCompile(`(?m)^def\s+([A-Za-z_][A-Za-z0-9_]*)`),
	regexp.MustCompile(`(?m)^class\s+([A-Za-z_][A-Za-z0-9_]*)`),
	regexp.MustCompile(`(?m)^export\s+(?:async\s+)?function\s+([A-Za-z_][A-Za-z0-9_]*)`),
	regexp.MustCompile(`(?m)^(?:async\s+)?function\s+([A-Za-z_][A-Za-z0-9_]*)`),
	regexp.MustCompile(`(?m)^(?:const|let|var)\s+([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(?:async\s*)?\(`),
}

func (Structural) Extract(ctx context.Context, result ingest.Result) ([]Unit, error) {
	units := make([]Unit, 0)
	for _, artifact := range result.Artifacts {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if artifact.Kind != "markdown" && artifact.Kind != "code" {
			continue
		}
		unit := unitFor(result.Source, artifact)
		if unit.Title == "" {
			continue
		}
		units = append(units, unit)
	}
	sort.Slice(units, func(i, j int) bool { return units[i].ID < units[j].ID })
	return units, nil
}

func unitFor(source string, artifact ingest.Artifact) Unit {
	headings := headingsOf(artifact.Text)
	symbols := symbolsOf(artifact.Text)

	title := ""
	if len(headings) > 0 {
		title = headings[0]
	} else {
		base := filepath.Base(artifact.Path)
		title = strings.TrimSuffix(base, filepath.Ext(base))
	}
	if title == "" {
		return Unit{}
	}

	category := categoryOf(artifact)
	confidence := 0.30
	if artifact.Kind == "markdown" && len(headings) >= 2 {
		confidence = 0.40
	}
	if artifact.Kind == "code" && len(symbols) >= 3 {
		confidence = 0.40
	}

	return Unit{
		ID:          unitID(source, artifact.Path, title),
		Source:      source,
		Title:       title,
		Behavior:    fmt.Sprintf("%s reference in %s: %d heading(s), %d symbol(s).", category, artifact.Path, len(headings), len(symbols)),
		Category:    category,
		Artifacts:   []string{artifact.Path},
		Headings:    headings,
		Symbols:     symbols,
		Confidence:  confidence,
		ExtractedBy: "structural",
	}
}

func categoryOf(artifact ingest.Artifact) string {
	path := strings.ToLower(artifact.Path)
	switch {
	case strings.HasPrefix(path, "skills/"):
		return "skill"
	case strings.HasPrefix(path, "scripts/"):
		return "tooling"
	case artifact.Kind == "markdown":
		return "documentation"
	case artifact.Kind == "code":
		return "code-reference"
	}
	return "reference"
}

func headingsOf(text string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 8)
	for _, match := range headingPattern.FindAllStringSubmatch(text, -1) {
		if len(match) < 3 {
			continue
		}
		title := clean(match[2])
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		out = append(out, title)
		if len(out) == 8 {
			break
		}
	}
	return out
}

func symbolsOf(text string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 20)
	for _, pattern := range symbolPatterns {
		for _, match := range pattern.FindAllStringSubmatch(text, -1) {
			if len(match) < 2 {
				continue
			}
			name := match[1]
			if seen[name] || len(name) < 3 {
				continue
			}
			seen[name] = true
			out = append(out, name)
			if len(out) == 20 {
				return out
			}
		}
	}
	return out
}

func clean(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "#*_`")
	value = strings.Join(strings.Fields(value), " ")
	if len(value) > 80 {
		value = value[:80]
	}
	return value
}

func unitID(source, path, title string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{source, path, strings.ToLower(title)}, "|")))
	return hex.EncodeToString(sum[:])[:16]
}
