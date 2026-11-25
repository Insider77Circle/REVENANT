// Package knowledge persists extracted units and rejects near-duplicates so the
// registry grows with genuinely new material rather than repeated forks.
package knowledge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/Autumn-27/artex/loopc/extract"
)

const noveltyThreshold = 0.8

type Store struct {
	path string
	mu   sync.Mutex
}

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, os.ErrInvalid
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &Store{path: path}, file.Close()
}

func (s *Store) Path() string { return s.path }

func (s *Store) Units() ([]extract.Unit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func (s *Store) load() ([]extract.Unit, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []extract.Unit
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var unit extract.Unit
		if err := json.Unmarshal([]byte(line), &unit); err != nil {
			return nil, err
		}
		out = append(out, unit)
	}
	return out, nil
}

// Append stores units that are neither identical nor near-duplicates.
func (s *Store) Append(units []extract.Unit) (int, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, err := s.load()
	if err != nil {
		return 0, 0, err
	}
	signatures := make([]map[string]bool, 0, len(existing))
	ids := map[string]bool{}
	for _, unit := range existing {
		ids[unit.ID] = true
		signatures = append(signatures, tokens(unit))
	}

	added, duplicates := 0, 0
	file, err := os.OpenFile(s.path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	for _, unit := range units {
		if ids[unit.ID] {
			duplicates++
			continue
		}
		sig := tokens(unit)
		novel := true
		for _, other := range signatures {
			if jaccard(sig, other) >= noveltyThreshold {
				novel = false
				break
			}
		}
		if !novel {
			duplicates++
			continue
		}
		line, err := json.Marshal(unit)
		if err != nil {
			return added, duplicates, err
		}
		if _, err := file.Write(append(line, '\n')); err != nil {
			return added, duplicates, err
		}
		ids[unit.ID] = true
		signatures = append(signatures, sig)
		added++
	}
	return added, duplicates, nil
}

func (s *Store) Find(id string) (extract.Unit, bool, error) {
	units, err := s.Units()
	if err != nil {
		return extract.Unit{}, false, err
	}
	for _, unit := range units {
		if unit.ID == id {
			return unit, true, nil
		}
	}
	return extract.Unit{}, false, nil
}

func tokens(unit extract.Unit) map[string]bool {
	set := map[string]bool{}
	parts := []string{unit.Title, unit.Behavior, unit.Category}
	parts = append(parts, unit.Headings...)
	parts = append(parts, unit.Symbols...)
	for _, part := range parts {
		for _, token := range strings.FieldsFunc(strings.ToLower(part), func(r rune) bool {
			return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
		}) {
			if len(token) >= 3 {
				set[token] = true
			}
		}
	}
	return set
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for token := range a {
		if b[token] {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// SortedSources lists distinct source names present in the store.
func (s *Store) SortedSources() ([]string, error) {
	units, err := s.Units()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, unit := range units {
		if !seen[unit.Source] {
			seen[unit.Source] = true
			out = append(out, unit.Source)
		}
	}
	sort.Strings(out)
	return out, nil
}
