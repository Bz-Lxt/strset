package strset

import (
	"errors"
	"testing"
)

func TestAddDedupSorted(t *testing.T) {
	s := New()
	if err := s.Add("b"); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("a"); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("b"); err != nil {
		t.Fatal(err)
	}
	got := s.Members()
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("want [a b], got %v", got)
	}
	if s.Len() != 2 {
		t.Fatalf("Len=%d want 2", s.Len())
	}
	if !s.Has("a") || s.Has("z") {
		t.Fatal("Has mismatch")
	}
}

func TestMembersCopyIsolated(t *testing.T) {
	s := New()
	if err := s.Add("a"); err != nil {
		t.Fatal(err)
	}
	got := s.Members()
	got[0] = "z"
	again := s.Members()
	if again[0] != "a" {
		t.Fatalf("Members copy leaked, got %v", again)
	}
}

func TestAddEmpty(t *testing.T) {
	s := New()
	err := s.Add("")
	if !errors.Is(err, ErrEmpty) {
		t.Fatalf("want ErrEmpty, got %v", err)
	}
}

func TestRemoveSilent(t *testing.T) {
	s := New()
	s.Remove("missing")
	if err := s.Add("a"); err != nil {
		t.Fatal(err)
	}
	s.Remove("a")
	if s.Len() != 0 {
		t.Fatalf("Len=%d want 0", s.Len())
	}
}
