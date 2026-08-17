package strset_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/strset"
)

func TestParallelAddKeepsMembers(t *testing.T) {
	s := strset.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			if err := s.Add(fmt.Sprintf("m%d", i)); err != nil {
				t.Errorf("add: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if s.Len() != n {
		t.Fatalf("Len=%d want %d", s.Len(), n)
	}
	for i := 0; i < n; i++ {
		if !s.Has(fmt.Sprintf("m%d", i)) {
			t.Fatalf("missing m%d", i)
		}
	}
}
