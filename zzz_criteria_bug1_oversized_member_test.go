package strset_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Bz-Lxt/strset"
)

func TestOversizedMemberMatchesSentinel(t *testing.T) {
	s := strset.New()
	ok := strings.Repeat("m", 64)
	if err := s.Add(ok); err != nil {
		t.Fatalf("64-byte member should be accepted: %v", err)
	}
	long := strings.Repeat("m", 65)
	err := s.Add(long)
	if !errors.Is(err, strset.ErrTooLong) {
		t.Fatalf("want ErrTooLong, got %v", err)
	}
	if s.Has(long) {
		t.Fatal("oversized member should not be stored")
	}
}
