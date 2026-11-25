package capsule

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func tempRegistry(t *testing.T) *Registry {
	t.Helper()
	path := filepath.Join(t.TempDir(), "registry.jsonl")
	r, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return r
}

func mustNew(t *testing.T, title string) Capsule {
	t.Helper()
	c, err := New("technique", title, "does a thing", Source{Repo: "example/fork", Commit: "abc123"}, 0.7, []string{"source:abc123"})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	return c
}

func TestAppendBuildsAChain(t *testing.T) {
	r := tempRegistry(t)
	first, err := r.Append(mustNew(t, "first"))
	if err != nil {
		t.Fatalf("append first: %v", err)
	}
	second, err := r.Append(mustNew(t, "second"))
	if err != nil {
		t.Fatalf("append second: %v", err)
	}
	if first.PrevHash != "" {
		t.Fatalf("first prev_hash = %q, want empty", first.PrevHash)
	}
	if second.PrevHash != first.Hash {
		t.Fatalf("second prev_hash = %q, want %q", second.PrevHash, first.Hash)
	}
	if err := r.Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
	records, err := r.Records()
	if err != nil || len(records) != 2 {
		t.Fatalf("records = %d, err = %v", len(records), err)
	}
}

func TestDuplicateIsRefused(t *testing.T) {
	r := tempRegistry(t)
	c := mustNew(t, "same")
	if _, err := r.Append(c); err != nil {
		t.Fatalf("first append: %v", err)
	}
	if _, err := r.Append(c); err != ErrDuplicate {
		t.Fatalf("second append err = %v, want ErrDuplicate", err)
	}
}

func TestRegistryCannotRecordAdoption(t *testing.T) {
	r := tempRegistry(t)
	c := mustNew(t, "adopt me")
	c.Status = StatusAdopted
	if _, err := r.Append(c); err != ErrAdopted {
		t.Fatalf("err = %v, want ErrAdopted", err)
	}
}

func TestTamperingIsDetected(t *testing.T) {
	r := tempRegistry(t)
	if _, err := r.Append(mustNew(t, "one")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Append(mustNew(t, "two")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(r.Path())
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(data), "does a thing", "does something else", 1)
	if err := os.WriteFile(r.Path(), []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.Verify(); err == nil {
		t.Fatal("verify passed on tampered registry")
	}
}

func TestHashCoversEveryField(t *testing.T) {
	c := mustNew(t, "hash")
	if !c.HashOK() {
		t.Fatal("fresh capsule should verify")
	}
	c.Confidence = 0.1
	if c.HashOK() {
		t.Fatal("hash did not cover confidence")
	}
}

func TestNewValidatesInput(t *testing.T) {
	cases := []struct{ kind, title, behavior string }{
		{"exploit", "t", "b"},
		{"technique", "", "b"},
		{"technique", "t", ""},
	}
	for _, tc := range cases {
		if _, err := New(tc.kind, tc.title, tc.behavior, Source{}, 0.5, nil); err == nil {
			t.Fatalf("expected error for %+v", tc)
		}
	}
	if _, err := New("technique", "t", "b", Source{}, 1.5, nil); err == nil {
		t.Fatal("expected confidence range error")
	}
}

func TestConcurrentAppendKeepsChainValid(t *testing.T) {
	r := tempRegistry(t)
	const n = 32
	capsules := make([]Capsule, n)
	for i := 0; i < n; i++ {
		c, err := New("technique", fmt.Sprintf("concurrent-%d", i), "does a thing",
			Source{Repo: "example/fork", Commit: "abc123"}, 0.5, nil)
		if err != nil {
			t.Fatal(err)
		}
		capsules[i] = c
	}
	var wg sync.WaitGroup
	errorsCh := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(c Capsule) {
			defer wg.Done()
			if _, err := r.Append(c); err != nil {
				errorsCh <- err
			}
		}(capsules[i])
	}
	wg.Wait()
	close(errorsCh)
	for err := range errorsCh {
		t.Fatalf("append: %v", err)
	}
	records, err := r.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != n {
		t.Fatalf("records = %d, want %d", len(records), n)
	}
	if err := r.Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
}
