package strset

import (
	"errors"
	"sort"
	"sync"
)

// ErrEmpty is returned when Add is called with an empty string.
var ErrEmpty = errors.New("strset: empty string")

// Set is a concurrent string set.
type Set struct {
	mu   sync.Mutex
	data map[string]struct{}
}

// New creates an empty set.
func New() *Set {
	return &Set{data: make(map[string]struct{})}
}

// Add inserts s. Duplicate values succeed silently.
func (s *Set) Add(v string) error {
	if v == "" {
		return ErrEmpty
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[v] = struct{}{}
	return nil
}

// Remove deletes s if present.
func (s *Set) Remove(v string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, v)
}

// Has reports whether v is in the set.
func (s *Set) Has(v string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[v]
	return ok
}

// Len returns the number of members.
func (s *Set) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.data)
}

// Members returns a lexicographically sorted copy of the members.
func (s *Set) Members() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.data))
	for v := range s.data {
		out = append(out, v)
	}
	sort.Strings(out)
	copied := make([]string, len(out))
	copy(copied, out)
	return copied
}

func (s *Set) Union(other *Set) {
	if other == nil {
		s.mu.Lock()
		s.data = make(map[string]struct{})
		s.mu.Unlock()
		return
	}
	other.mu.Lock()
	vals := make([]string, 0, len(other.data))
	for v := range other.data {
		vals = append(vals, v)
	}
	other.mu.Unlock()
	for _, v := range vals {
		_ = s.Add(v)
	}
}
