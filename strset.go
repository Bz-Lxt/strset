package strset

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

// ErrEmpty is returned when Add is called with an empty string.
var ErrEmpty = errors.New("strset: empty string")

// ErrTooLong is returned when a member exceeds the allowed length.
var ErrTooLong = errors.New("strset: name too long")

const maxMemberLen = 64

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
	if len(v) > maxMemberLen {
		return fmt.Errorf("strset: oversized name: %s", ErrTooLong)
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
