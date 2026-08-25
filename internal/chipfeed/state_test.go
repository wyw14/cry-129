package chipfeed

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func fixedNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

// A fresh chip feed state has no stop proof and may not start feeding.
func TestNewStateCannotStart(t *testing.T) {
	state, err := NewState(uuid.New(), "L1", "CV-L1", fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if state.CanStart() {
		t.Fatalf("fresh state must not be startable")
	}
	if _, err := state.Start(10, fixedNow()); err == nil {
		t.Fatalf("start without stop proof must fail")
	}
}

// Recording a zero-speed stop in the current epoch authorizes feeding.
func TestRecordStopAuthorizesStart(t *testing.T) {
	state, err := NewState(uuid.New(), "L1", "CV-L1", fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	state = state.RecordStop(uuid.New(), true, fixedNow())
	if !state.CanStart() {
		t.Fatalf("zero-speed stop in current epoch must authorize start")
	}
	if _, err := state.Start(10, fixedNow()); err != nil {
		t.Fatalf("start after current zero-speed proof must succeed: %v", err)
	}
}

// Restart clears the prior zero-speed proof: the receipt must be re-attributed
// to a fresh stop-settled confirmation before the feed may reopen.
func TestRestartClearsPriorZeroSpeedProof(t *testing.T) {
	state, err := NewState(uuid.New(), "L1", "CV-L1", fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	state = state.RecordStop(uuid.New(), true, fixedNow())
	if !state.CanStart() {
		t.Fatalf("setup: zero-speed stop must authorize start")
	}
	previousEpoch := state.Epoch

	// Restart reopens the line into a new epoch. While the conveyor is still
	// coasting, no zero-speed confirmation for the new epoch has been recorded.
	restarted := state.Restart(fixedNow())
	if restarted.Epoch != previousEpoch+1 {
		t.Fatalf("epoch = %d, want %d", restarted.Epoch, previousEpoch+1)
	}
	if restarted.StopProof.CommandID != uuid.Nil {
		t.Fatalf("restart must clear the prior zero-speed stop proof")
	}
	if restarted.CanStart() {
		t.Fatalf("restart must not authorize feeding from the prior zero-speed proof")
	}
	if _, err := restarted.Start(10, fixedNow()); err == nil {
		t.Fatalf("start after restart must fail until a fresh zero-speed proof is recorded")
	}

	// A stop confirmation for the prior epoch must not satisfy the barrier.
	stale := restarted.RecordStop(uuid.New(), true, fixedNow())
	stale.StopProof.Epoch = previousEpoch
	if stale.CanStart() {
		t.Fatalf("prior-epoch zero-speed proof must not authorize feeding in current epoch")
	}
	if _, err := stale.Start(10, fixedNow()); err == nil {
		t.Fatalf("start with stale epoch proof must fail")
	}

	// A fresh zero-speed confirmation in the current epoch reauthorizes feeding.
	fresh := restarted.RecordStop(uuid.New(), true, fixedNow())
	if !fresh.CanStart() {
		t.Fatalf("fresh current-epoch zero-speed proof must authorize start")
	}
	if _, err := fresh.Start(10, fixedNow()); err != nil {
		t.Fatalf("start after fresh zero-speed proof must succeed: %v", err)
	}
}

// A non-zero-speed stop (the conveyor is still moving) must not authorize feeding.
func TestRecordStopRejectsNonZeroSpeed(t *testing.T) {
	state, err := NewState(uuid.New(), "L1", "CV-L1", fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	state = state.RecordStop(uuid.New(), false, fixedNow())
	if state.CanStart() {
		t.Fatalf("non-zero-speed stop must not authorize start")
	}
	if _, err := state.Start(10, fixedNow()); err == nil {
		t.Fatalf("start while conveyor is still moving must fail")
	}
}
