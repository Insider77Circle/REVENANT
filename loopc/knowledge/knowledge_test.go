package knowledge

import (
	"path/filepath"
	"testing"

	"github.com/Autumn-27/artex/loopc/extract"
)

func unit(id, title string) extract.Unit {
	return extract.Unit{
		ID: id, Source: "s", Title: title,
		Behavior: "skill reference for " + title + " in skills/" + title + "/SKILL.md.",
		Category: "skill-" + title,
		Headings: []string{title + "-heading"},
	}
}

func TestAppendAndExactDedupe(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "units.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	added, duplicates, err := store.Append([]extract.Unit{unit("a", "recon"), unit("b", "enumeration")})
	if err != nil || added != 2 || duplicates != 0 {
		t.Fatalf("first append: added=%d dup=%d err=%v", added, duplicates, err)
	}
	added, duplicates, err = store.Append([]extract.Unit{unit("a", "recon"), unit("b", "enumeration")})
	if err != nil || added != 0 || duplicates != 2 {
		t.Fatalf("second append: added=%d dup=%d err=%v", added, duplicates, err)
	}
	units, err := store.Units()
	if err != nil || len(units) != 2 {
		t.Fatalf("units = %d err=%v", len(units), err)
	}
}

func TestNearDuplicateIsRejected(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "units.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Append([]extract.Unit{unit("a", "recon")}); err != nil {
		t.Fatal(err)
	}
	added, duplicates, err := store.Append([]extract.Unit{unit("different-id", "recon")})
	if err != nil {
		t.Fatal(err)
	}
	if added != 0 || duplicates != 1 {
		t.Fatalf("near duplicate: added=%d dup=%d", added, duplicates)
	}
}

func TestPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "units.jsonl")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Append([]extract.Unit{unit("a", "recon")}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	units, err := reopened.Units()
	if err != nil || len(units) != 1 {
		t.Fatalf("units after reopen = %d err=%v", len(units), err)
	}
	if _, ok, err := reopened.Find("a"); err != nil || !ok {
		t.Fatalf("find: ok=%v err=%v", ok, err)
	}
}
