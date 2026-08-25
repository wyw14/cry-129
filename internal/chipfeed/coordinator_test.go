package chipfeed

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
)

func boardNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

// After a conveyor blockage, the line is restarted. While the equipment is
// still coasting (no fresh zero-speed confirmation for the new epoch), the
// feed must stay closed even though the prior cycle left a zero-speed stop
// record on the interlock board. Only a current-epoch stop-settled proof
// may reopen the feed.
func TestCoordinatorRestartBlocksStartUntilFreshZeroSpeed(t *testing.T) {
	board := interlock.NewBoard()
	clock := boardNow
	coordinator := NewCoordinator(board, clock)

	campaignID := uuid.New()
	conveyor := "CV-L1"
	coordinator.states[campaignID] = State{
		CampaignID: campaignID,
		Line:       "L1",
		Epoch:      1,
		Conveyor:   conveyor,
		UpdatedAt:  clock(),
	}

	// Prior cycle: the conveyor stopped and a zero-speed proof was recorded.
	if _, err := coordinator.Stop(campaignID, uuid.New(), true); err != nil {
		t.Fatalf("stop: %v", err)
	}
	priorEpoch := coordinator.states[campaignID].Epoch

	// Start was permitted in the prior epoch.
	if _, err := coordinator.Start(campaignID, 10); err != nil {
		t.Fatalf("start in prior epoch must succeed: %v", err)
	}

	// Restart reopens the line into a new epoch. The conveyor is coasting.
	if _, err := coordinator.Restart(campaignID); err != nil {
		t.Fatalf("restart: %v", err)
	}
	restarted, _ := coordinator.State(campaignID)
	if restarted.Epoch != priorEpoch+1 {
		t.Fatalf("epoch = %d, want %d", restarted.Epoch, priorEpoch+1)
	}
	if restarted.StopProof.CommandID != uuid.Nil {
		t.Fatalf("restart must clear the prior stop proof")
	}

	// The prior zero-speed board proof is still on file, but it belongs to the
	// prior epoch, so the feed must stay closed while the conveyor coasts.
	if _, err := coordinator.Start(campaignID, 10); err == nil {
		t.Fatalf("start after restart must fail until a fresh zero-speed proof is recorded")
	}

	// A fresh zero-speed confirmation in the current epoch reauthorizes feeding.
	if _, err := coordinator.Stop(campaignID, uuid.New(), true); err != nil {
		t.Fatalf("fresh stop: %v", err)
	}
	if _, err := coordinator.Start(campaignID, 10); err != nil {
		t.Fatalf("start after fresh zero-speed proof must succeed: %v", err)
	}
}

// A stop recorded while the conveyor is still moving (zeroSpeed=false) must
// leave the feed closed even in the current epoch.
func TestCoordinatorStopRejectsNonZeroSpeed(t *testing.T) {
	board := interlock.NewBoard()
	clock := boardNow
	coordinator := NewCoordinator(board, clock)

	campaignID := uuid.New()
	coordinator.states[campaignID] = State{
		CampaignID: campaignID,
		Line:       "L1",
		Epoch:      1,
		Conveyor:   "CV-L1",
		UpdatedAt:  clock(),
	}

	if _, err := coordinator.Stop(campaignID, uuid.New(), false); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if _, err := coordinator.Start(campaignID, 10); err == nil {
		t.Fatalf("start while conveyor is still moving must fail")
	}
}
