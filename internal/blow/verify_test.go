package blow

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
)

func TestConcurrentDigestersKeepBlowTankExclusive(t *testing.T) {
	coordinator := NewCoordinator(interlock.NewArbiter(time.Now), nil, time.Now)
	if _, err := coordinator.AddTank("BT-01", 100); err != nil {
		t.Fatal(err)
	}
	owners := []uuid.UUID{uuid.New(), uuid.New()}
	results := make(chan error, 2)
	var group sync.WaitGroup
	for _, owner := range owners {
		group.Add(1)
		go func(id uuid.UUID) {
			defer group.Done()
			_, err := coordinator.Acquire("BT-01", id, 1)
			results <- err
		}(owner)
	}
	group.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("successful reservations = %d", successes)
	}
}
