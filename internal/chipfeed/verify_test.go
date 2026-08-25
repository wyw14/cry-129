package chipfeed

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
)

func TestChipFeedRestartRequiresCurrentStopProof(t *testing.T) {
	board := interlock.NewBoard()
	coordinator := NewCoordinator(board, time.Now)
	campaignID := uuid.New()
	state, err := NewState(campaignID, "L1", "CV-1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	coordinator.states[campaignID] = state
	oldCommand := uuid.New()
	if _, err := coordinator.Stop(campaignID, oldCommand, true); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.Restart(campaignID); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.Start(campaignID, 5); err == nil {
		t.Fatal("stale stop proof was accepted")
	}
}
