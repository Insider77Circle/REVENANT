// Package build turns extracted technique units into staged SKILL.md drafts.
//
// The builder is deterministic - no model, no timestamps in the skill body - so
// identical units produce byte-identical SKILL.md bytes. Drafts are written to
// <ARTEX_LOOPC_DIR>/staged/<slug>/ and never into the live skills tree; a
// promotion branch is prepared only from an owner-approved governor receipt.
package build

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Autumn-27/artex/loopc/extract"
	"github.com/Autumn-27/artex/loopc/ingest"
	"github.com/Autumn-27/norma/skill"
)

const (
	MaxSkillBytes        = 20 << 10
	MaxReferenceBytes    = 8 << 10
	MaxCodeLines         = 10
	MaxCopyleftCodeLines = 0
	MaxDescriptionChars  = 200
	MaxSlugChars         = 63
	OverlapLimit         = 0.20
	shingleWords         = 8
)

// Licence check outcomes recorded in draft.json.
const (
	LicenseCheckStandard = "standard"
	LicenseCheckCopyleft = "copyleft-behaviour-only"
	LicenseCheckUnknown  = "blocked-unknown"
)

// RequiredSections are the six headings every draft must carry.
var RequiredSections = []string{"When to use", "Procedure", "Verification", "Boundaries", "References", "Provenance"}

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,63}$`)
	// ErrDraftNotFound is returned when a staged draft id or slug is unknown.
	ErrDraftNotFound = errors.New("draft not found")
)

// Source is the transient description of the unit's origin. Text is the source
// artifact body used only for the clean-room overlap check; it is never stored.
type Source struct {
	Repo    string
	Commit  string
	Path    string
	License string
	Text    string
}

type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

type Draft struct {
	ID           string  `json:"id"`
	Slug         string  `json:"slug"`
	UnitID       string  `json:"unit_id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Repo         string  `json:"repo"`
	Commit       string  `json:"commit"`
	Path         string  `json:"path"`
	License      string  `json:"license"`
	LicenseCheck string  `json:"license_check"`
	ProposalID   string  `json:"proposal_id"`
	SkillSHA256  string  `json:"skill_sha256"`
	Checks       []Check `json:"checks"`
	CreatedAt    string  `json:"created_at"`
	SkillMD      string  `json:"-"`
}

// Failed lists the names of the checks that did not pass.
func (d Draft) Failed() []string {
	out := make([]string, 0, 2)
	for _, check := range d.Checks {
		if !check.OK {
			out = append(out, check.Name)
		}
	}
	return out
}

type Builder struct {
	// SkillDir is the live skills tree; an existing name there blocks a draft.
	SkillDir string
	// Now is injectable so tests can produce byte-identical draft.json.
	Now func() time.Time
}

func (b Builder) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

// SlugFor derives a valid skill slug from a unit title. It never returns a path
// separator: every other character becomes a hyphen.
func SlugFor(title string) (string, error) {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(title) {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > MaxSlugChars {
		slug = strings.Trim(slug[:MaxSlugChars], "-")
	}
	if !slugPattern.MatchString(slug) {
		return slug, fmt.Errorf("title %q does not yield a valid slug (got %q)", title, slug)
	}
	return slug, nil
}

func descriptionFor(unit extract.Unit, source Source) string {
	title := strings.Join(strings.Fields(strings.TrimSpace(unit.Title)), " ")
	if title == "" {
		title = "reference technique"
	}
	origin := strings.TrimSpace(source.Repo)
	if origin == "" {
		origin = strings.TrimSpace(source.Path)
	}
	if origin == "" {
		origin = "an ingested source"
	}
	description := fmt.Sprintf("Behaviour-only technique for %s, learned from %s.", strings.TrimSuffix(title, "."), origin)
	if len(description) > MaxDescriptionChars {
		description = strings.TrimSpace(description[:MaxDescriptionChars-1]) + "."
	}
	return description
}

func licenseClass(license string) string {
	trimmed := strings.TrimSpace(license)
	switch {
	case trimmed == "", strings.EqualFold(trimmed, "unknown"), strings.EqualFold(trimmed, "NOASSERTION"):
		return "unknown"
	case isCopyleft(trimmed):
		return "copyleft"
	default:
		return "permissive"
	}
}

func isCopyleft(license string) bool {
	upper := strings.ToUpper(license)
	for _, marker := range []string{"AGPL", "LGPL", "GPL", "MPL", "EPL", "CDDL", "CC-BY-SA"} {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	return false
}

func licenseCheckName(class string) string {
	switch class {
	case "copyleft":
		return LicenseCheckCopyleft
	case "unknown":
		return LicenseCheckUnknown
	default:
		return LicenseCheckStandard
	}
}

func draftID(slug, unitID string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{"loopc-draft", slug, unitID}, "|")))
	return hex.EncodeToString(sum[:])[:16]
}

func proposalID(draftID string) string {
	sum := sha256.Sum256([]byte("loopc-draft-proposal|" + draftID))
	return "draft-" + hex.EncodeToString(sum[:])[:16]
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func detailOf(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func descriptionOK(description string) (bool, string) {
	switch {
	case description == "":
		return false, "description is empty"
	case len(description) > MaxDescriptionChars:
		return false, fmt.Sprintf("description is %d chars; limit %d", len(description), MaxDescriptionChars)
	case strings.ContainsAny(description, "\r\n"):
		return false, "description must be a single line"
	}
	return true, ""
}

func provenanceComplete(draft Draft) bool {
	return draft.Repo != "" && draft.Commit != "" && draft.Path != "" && draft.License != ""
}

// Build renders and checks one draft. It fails closed: every check is recorded
// in Draft.Checks, and any failure is returned as an error. The draft body is
// returned even on failure so an operator can inspect it.
func (b Builder) Build(unit extract.Unit, source Source) (Draft, error) {
	draft := Draft{
		UnitID: strings.TrimSpace(unit.ID), Title: strings.TrimSpace(unit.Title),
		Repo: strings.TrimSpace(source.Repo), Commit: strings.TrimSpace(source.Commit),
		Path: strings.TrimSpace(source.Path), License: strings.TrimSpace(source.License),
		CreatedAt: b.now().UTC().Format(time.RFC3339),
	}
	checks := make([]Check, 0, 12)
	add := func(name string, ok bool, detail string) {
		checks = append(checks, Check{Name: name, OK: ok, Detail: detail})
	}

	slug, slugErr := SlugFor(unit.Title)
	draft.Slug = slug
	draft.ID = draftID(slug, draft.UnitID)
	draft.ProposalID = proposalID(draft.ID)
	add("slug", slugErr == nil, detailOf(slugErr))
	if slugErr == nil && b.SkillDir != "" {
		_, statErr := os.Stat(filepath.Join(b.SkillDir, slug))
		detail := ""
		switch {
		case statErr == nil:
			detail = "slug already exists in the live skills tree"
		case !os.IsNotExist(statErr):
			detail = "could not check the live skills tree: " + statErr.Error()
		}
		add("slug-unique", os.IsNotExist(statErr), detail)
	}

	draft.Description = descriptionFor(unit, source)
	descOK, descDetail := descriptionOK(draft.Description)
	add("description", descOK, descDetail)

	class := licenseClass(draft.License)
	draft.LicenseCheck = licenseCheckName(class)
	add("licence", class != "unknown", fmt.Sprintf("%q resolves to %s", draft.License, class))

	add("provenance", provenanceComplete(draft), fmt.Sprintf("repo=%t commit=%t path=%t licence=%t",
		draft.Repo != "", draft.Commit != "", draft.Path != "", draft.License != ""))

	if slugErr != nil {
		add("document", false, "not evaluated: invalid slug")
	} else {
		doc := render(unit, source, slug, draft.Description, draft.LicenseCheck)
		draft.SkillMD = doc
		code := codeLines(doc)
		limit := MaxCodeLines
		if class == "copyleft" {
			limit = MaxCopyleftCodeLines
		}
		add("code-blocks", code <= limit, fmt.Sprintf("%d code line(s); limit %d", code, limit))
		ratio := overlapRatio(doc, source.Text)
		add("overlap", ratio < OverlapLimit, fmt.Sprintf("%.0f%% of draft shingles appear in the source; limit %.0f%%", ratio*100, OverlapLimit*100))
		add("secrets", !ingest.ContainsSecret(doc), "a secret pattern matched")
		refs := sectionBody(doc, "References")
		add("size", len(doc) <= MaxSkillBytes && len(refs) <= MaxReferenceBytes,
			fmt.Sprintf("skill %d bytes (limit %d); references %d bytes (limit %d)", len(doc), MaxSkillBytes, len(refs), MaxReferenceBytes))
		sectionErr := checkSections(doc)
		add("sections", sectionErr == nil, detailOf(sectionErr))
		parsed, parseDetail := parsesWithLoader(slug, doc)
		add("frontmatter", parsed, parseDetail)
		if class == "copyleft" {
			attributed := strings.Contains(doc, draft.Repo) && strings.Contains(doc, draft.Commit) && strings.Contains(doc, draft.License)
			add("licence-attribution", attributed, "copyleft draft must name the repo, commit and SPDX licence in References")
		}
	}

	draft.Checks = checks
	if draft.SkillMD != "" {
		draft.SkillSHA256 = sha256Hex(draft.SkillMD)
	}
	if failed := draft.Failed(); len(failed) > 0 {
		return draft, fmt.Errorf("draft %q failed checks: %s", draft.Slug, strings.Join(failed, ", "))
	}
	return draft, nil
}

// render produces the deterministic skill body. No timestamps or random values
// appear here; provenance comes from the unit and the pinned source.
func render(unit extract.Unit, source Source, slug, description, licenseCheck string) string {
	title := strings.Join(strings.Fields(strings.TrimSpace(unit.Title)), " ")
	if title == "" {
		title = slug
	}
	repo := strings.TrimSpace(source.Repo)
	if repo == "" {
		repo = "(repository not recorded)"
	}
	commit := strings.TrimSpace(source.Commit)
	if commit == "" {
		commit = "(commit not recorded)"
	}
	path := strings.TrimSpace(source.Path)
	if path == "" {
		path = "(path not recorded)"
	}
	license := strings.TrimSpace(source.License)
	if license == "" {
		license = "(licence not recorded)"
	}
	behavior := strings.TrimSpace(unit.Behavior)
	if behavior == "" {
		behavior = "apply the technique exactly as the source describes, in your own words"
	}
	category := strings.TrimSpace(unit.Category)
	if category == "" {
		category = "reference"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "---\nname: %s\ndescription: %s\n---\n\n", slug, yamlQuote(description))
	fmt.Fprintf(&b, "# %s\n\n", title)
	b.WriteString("## When to use\n\n")
	fmt.Fprintf(&b, "Use this when a task needs the %s behaviour captured from `%s` at `%s`.\n\n", category, repo, commit)
	b.WriteString("## Procedure\n\n")
	b.WriteString("1. Confirm the preconditions the source technique assumes.\n")
	fmt.Fprintf(&b, "2. Apply the behaviour without copying source code: %s\n", behavior)
	b.WriteString("3. Record the observed result and stop if it does not match the expected outcome.\n\n")
	b.WriteString("## Verification\n\n")
	b.WriteString("- Repeat the procedure once and confirm the same outcome.\n")
	b.WriteString("- Confirm no step depends on target-specific credentials or values.\n\n")
	b.WriteString("## Boundaries\n\n")
	b.WriteString("- Behaviour-only summary; source code is not reproduced.\n")
	b.WriteString("- Use only inside an authorized engagement.\n\n")
	b.WriteString("## References\n\n")
	fmt.Fprintf(&b, "- Source: `%s` at `%s` (`%s`)\n", repo, commit, path)
	fmt.Fprintf(&b, "- Licence: %s\n\n", license)
	b.WriteString("## Provenance\n\n")
	fmt.Fprintf(&b, "- Unit: `%s` (extractor: %s)\n", strings.TrimSpace(unit.ID), strings.TrimSpace(unit.ExtractedBy))
	fmt.Fprintf(&b, "- Licence check: %s\n", licenseCheck)
	return b.String()
}

// yamlQuote renders a single-line double-quoted YAML scalar.
func yamlQuote(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func sectionBody(doc, name string) string {
	marker := "## " + name
	idx := strings.Index(doc, marker)
	if idx < 0 {
		return ""
	}
	rest := doc[idx+len(marker):]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest)
}

func checkSections(doc string) error {
	for _, name := range RequiredSections {
		if !strings.Contains(doc, "## "+name) {
			return fmt.Errorf("missing section %q", name)
		}
	}
	if strings.TrimSpace(sectionBody(doc, "Procedure")) == "" {
		return errors.New("Procedure section is empty")
	}
	return nil
}

func codeLines(doc string) int {
	lines := 0
	inBlock := false
	for _, line := range strings.Split(doc, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inBlock = !inBlock
			continue
		}
		if inBlock {
			lines++
		}
	}
	return lines
}

func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'))
	})
}

func shingles(list []string, n int) map[string]bool {
	out := map[string]bool{}
	if len(list) < n {
		return out
	}
	for i := 0; i+n <= len(list); i++ {
		out[strings.Join(list[i:i+n], " ")] = true
	}
	return out
}

func overlapRatio(draftText, sourceText string) float64 {
	draftShingles := shingles(words(draftText), shingleWords)
	if len(draftShingles) == 0 || strings.TrimSpace(sourceText) == "" {
		return 0
	}
	sourceShingles := shingles(words(sourceText), shingleWords)
	hits := 0
	for shingle := range draftShingles {
		if sourceShingles[shingle] {
			hits++
		}
	}
	return float64(hits) / float64(len(draftShingles))
}

// parsesWithLoader validates the draft with the same parser ARTEX uses. It
// writes the document to a throwaway directory; nothing touches the live tree.
func parsesWithLoader(slug, doc string) (bool, string) {
	tmp, err := os.MkdirTemp("", "loopc-draft-parse-*")
	if err != nil {
		return false, err.Error()
	}
	defer os.RemoveAll(tmp)
	dir := filepath.Join(tmp, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err.Error()
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(doc), 0o644); err != nil {
		return false, err.Error()
	}
	registry, err := skill.LoadDir(tmp)
	if err != nil {
		return false, err.Error()
	}
	parsed, ok := registry.Get(slug)
	if !ok {
		return false, "loader did not return " + slug
	}
	if parsed.Name != slug {
		return false, fmt.Sprintf("frontmatter name %q does not match slug %q", parsed.Name, slug)
	}
	if strings.TrimSpace(parsed.Description) == "" {
		return false, "frontmatter description is empty after parsing"
	}
	return true, ""
}

// ---------------------------------------------------------------- staging

// WriteStaged writes SKILL.md and draft.json under root/<slug>. The slug is
// validated before any path is built, so a draft cannot escape the root.
func WriteStaged(root string, d Draft) (string, error) {
	if !slugPattern.MatchString(d.Slug) {
		return "", fmt.Errorf("invalid draft slug %q", d.Slug)
	}
	if strings.TrimSpace(d.SkillMD) == "" {
		return "", errors.New("draft has no skill body")
	}
	if strings.TrimSpace(root) == "" {
		return "", errors.New("staging root is required")
	}
	dir := filepath.Join(root, d.Slug)
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("draft path escapes the staging root")
	}
	if data, readErr := os.ReadFile(filepath.Join(dir, "draft.json")); readErr == nil {
		var existing Draft
		if json.Unmarshal(data, &existing) == nil && existing.ID != "" && existing.ID != d.ID {
			return "", fmt.Errorf("slug %q is already staged for draft %s", d.Slug, existing.ID)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(d.SkillMD), 0o644); err != nil {
		return "", err
	}
	payload, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "draft.json"), append(payload, '\n'), 0o644); err != nil {
		return "", err
	}
	return dir, nil
}

// ListStaged returns every staged draft, sorted by slug. A missing staging root
// is an empty list, not an error.
func ListStaged(root string) ([]Draft, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]Draft, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, entry.Name(), "draft.json"))
		if err != nil {
			continue
		}
		var draft Draft
		if err := json.Unmarshal(data, &draft); err != nil {
			continue
		}
		out = append(out, draft)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out, nil
}

// LoadStaged finds a draft by id or slug and loads its SKILL.md.
func LoadStaged(root, id string) (Draft, error) {
	drafts, err := ListStaged(root)
	if err != nil {
		return Draft{}, err
	}
	for _, draft := range drafts {
		if draft.ID != id && draft.Slug != id {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, draft.Slug, "SKILL.md"))
		if err != nil {
			return Draft{}, err
		}
		draft.SkillMD = string(body)
		return draft, nil
	}
	return Draft{}, ErrDraftNotFound
}

// RemoveStaged deletes a staged draft directory. It never touches the live
// skills tree.
func RemoveStaged(root, id string) error {
	draft, err := LoadStaged(root, id)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, draft.Slug)
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("draft path escapes the staging root")
	}
	return os.RemoveAll(dir)
}
