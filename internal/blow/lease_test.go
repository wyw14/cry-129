package blow

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
)

// newTestCoordinator builds a coordinator with a deterministic clock so tests
// do not depend on wall time or the on-disk journal.
func newTestCoordinator() *Coordinator {
	clock := func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	arbiter := interlock.NewArbiter(clock)
	c := NewCoordinator(arbiter, nil, clock)
	return c
}

// TestAcquireGrantsUniqueTank reproduces the shared blow-tank arbitration bug:
// two campaigns that finish cooking at the same time must not both reserve the
// same tank. Only the winner reserves the tank; the loser must fail and must
// not have released any pulp into it.
func TestAcquireGrantsUniqueTank(t *testing.T) {
	c := newTestCoordinator()
	if _, err := c.AddTank("BT-01", 250); err != nil {
		t.Fatal(err)
	}

	first := uuid.New()
	second := uuid.New()

	var (
		wg      sync.WaitGroup
		results = make([]error, 2)
	)
	start := make(chan struct{})

	acquire := func(index int, campaign uuid.UUID) {
		defer wg.Done()
		<-start
		tank, err := c.Acquire("BT-01", campaign, 1)
		if err != nil {
			results[index] = err
			return
		}
		// A campaign that wins the slot begins receiving. A loser that wrongly
		// held a reservation could also reach here; the asserts below reject it.
		if _, err := c.Begin("BT-01", campaign); err != nil {
			results[index] = err
			return
		}
		if _, err := c.Receive("BT-01", campaign, 50); err != nil {
			results[index] = err
			return
		}
		_ = tank
	}

	wg.Add(2)
	go acquire(0, first)
	go acquire(1, second)
	close(start)
	wg.Wait()

	// Exactly one campaign must own the tank.
	successes := 0
	for i := 0; i < 2; i++ {
		if results[i] == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly one campaign to win the tank, got %d (errors: %v)", successes, results)
	}

	// The loser must be rejected (must wait), and must not have transferred pulp.
	tank, ok := c.Tank("BT-01")
	if !ok {
		t.Fatal("tank disappeared")
	}
	if tank.Owner == uuid.Nil {
		t.Fatal("winner did not take ownership of the tank")
	}
	if tank.Received != 50 {
		t.Fatalf("tank received = %v, want 50 from the single winner", tank.Received)
	}
	if tank.Received > 50 {
		t.Fatalf("both campaigns released pulp: tank received = %v", tank.Received)
	}

	// The arbiter key must be the tank name so the loser's lease never existed.
	if lease, active := c.arbiter.Current("BT-01"); !active || lease.Resource != "BT-01" {
		t.Fatalf("arbiter key is not the tank name: %+v active=%v", lease, active)
	}
	if _, active := c.arbiter.Current("BT-01/" + first.String()); active {
		t.Fatal("arbiter still exposes campaign-scoped key for the first campaign")
	}
	if _, active := c.arbiter.Current("BT-01/" + second.String()); active {
		t.Fatal("arbiter still exposes campaign-scoped key for the second campaign")
	}
}

// TestAcquireLoserMustWait verifies that a campaign that loses the slot cannot
// transfer pulp and that it can retry after the winner releases the tank.
func TestAcquireLoserMustWait(t *testing.T) {
	c := newTestCoordinator()
	if _, err := c.AddTank("BT-01", 250); err != nil {
		t.Fatal(err)
	}

	winner := uuid.New()
	loser := uuid.New()

	if _, err := c.Acquire("BT-01", winner, 1); err != nil {
		t.Fatalf("winner acquire: %v", err)
	}
	if _, err := c.Begin("BT-01", winner); err != nil {
		t.Fatalf("winner begin: %v", err)
	}
	if _, err := c.Receive("BT-01", winner, 80); err != nil {
		t.Fatalf("winner receive: %v", err)
	}

	// The loser must not be granted the tank while the winner holds it.
	if _, err := c.Acquire("BT-01", loser, 1); err == nil {
		t.Fatal("loser acquired the tank while it was held by the winner")
	}

	// The tank still belongs to the winner with its pulp intact.
	tank, _ := c.Tank("BT-01")
	if tank.Owner != winner {
		t.Fatalf("tank owner = %v, want winner", tank.Owner)
	}
	if tank.Received != 80 {
		t.Fatalf("tank received = %v, want 80", tank.Received)
	}

	// Winner hands over and resets, freeing the slot for the loser.
	if _, err := c.Complete("BT-01", winner); err != nil {
		t.Fatalf("winner complete: %v", err)
	}
	if _, err := c.Reset("BT-01", winner); err != nil {
		t.Fatalf("winner reset: %v", err)
	}

	// Now the loser can acquire the (now idle) tank on a fresh epoch.
	if _, err := c.Acquire("BT-01", loser, 1); err != nil {
		t.Fatalf("loser retry after reset: %v", err)
	}
	tank, _ = c.Tank("BT-01")
	if tank.Owner != loser {
		t.Fatalf("tank owner after retry = %v, want loser", tank.Owner)
	}
	if tank.Received != 0 {
		t.Fatalf("tank received after retry = %v, want 0", tank.Received)
	}
}

// TestAcquireSaturatedResourcesAreMutuallyExclusive ensures two distinct tanks
// do not interfere with each other while each is held by a campaign.
func TestAcquireSaturatedResourcesAreMutuallyExclusive(t *testing.T) {
	c := newTestCoordinator()
	if _, err := c.AddTank("BT-01", 250); err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddTank("BT-02", 250); err != nil {
		t.Fatal(err)
	}

	c1 := uuid.New()
	c2 := uuid.New()
	if _, err := c.Acquire("BT-01", c1, 1); err != nil {
		t.Fatalf("acquire BT-01 for c1: %v", err)
	}
	if _, err := c.Acquire("BT-02", c2, 1); err != nil {
		t.Fatalf("acquire BT-02 for c2: %v", err)
	}

	// Cross-attempts must fail: c2 cannot take BT-01, c1 cannot take BT-02.
	if _, err := c.Acquire("BT-01", c2, 1); err == nil {
		t.Fatal("c2 acquired BT-01 held by c1")
	}
	if _, err := c.Acquire("BT-02", c1, 1); err == nil {
		t.Fatal("c1 acquired BT-02 held by c2")
	}
}
