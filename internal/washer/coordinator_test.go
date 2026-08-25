package washer

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

// recordingExecutor is a MemoryExecutor whose Apply blocks until released, so a
// test can start a wash, abort it mid-step, and observe that the worker stops
// driving devices and Safe-resets everything it had touched.
type recordingExecutor struct {
	mu       sync.Mutex
	applied  []string
	safed    []string
	proceed  chan struct{}
	canceled chan struct{}
}

func newRecordingExecutor() *recordingExecutor {
	return &recordingExecutor{proceed: make(chan struct{}), canceled: make(chan struct{})}
}

func (e *recordingExecutor) Apply(ctx context.Context, step Step) error {
	e.mu.Lock()
	e.applied = append(e.applied, step.Name)
	e.mu.Unlock()
	select {
	case <-ctx.Done():
		close(e.canceled)
		return ctx.Err()
	case <-e.proceed:
		return nil
	}
}

func (e *recordingExecutor) Safe(ctx context.Context, step Step) error {
	e.mu.Lock()
	e.safed = append(e.safed, step.Name)
	e.mu.Unlock()
	return nil
}

func (e *recordingExecutor) snapshot() ([]string, []string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	applied := append([]string(nil), e.applied...)
	safed := append([]string(nil), e.safed...)
	return applied, safed
}

func testSteps() []Step {
	return []Step{
		{Name: "seal-displacement-valve", Device: "WV-DISPLACE", Target: "closed"},
		{Name: "start-filtrate-pump", Device: "WP-FILTRATE", Target: "running"},
		{Name: "open-shower-bank-a", Device: "WS-A", Target: "open"},
		{Name: "open-shower-bank-b", Device: "WS-B", Target: "open"},
	}
}

// TestAbortStopsWorkerAndSafesDevices is the regression test for the retired-
// batch incident: aborting a campaign while the wash worker is mid-sequence must
// propagate cancellation into the worker, stop applying further steps, and run
// a Safe reset on every device already driven.
func TestAbortStopsWorkerAndSafesDevices(t *testing.T) {
	executor := newRecordingExecutor()
	coordinator := NewCoordinator(executor, time.Now)

	campaign := model.Campaign{ID: uuid.New(), Epoch: 1}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if _, err := coordinator.Start(ctx, campaign, testSteps()); err != nil {
		t.Fatalf("start: %v", err)
	}

	// Give the worker a moment to begin the first step, then abort the campaign
	// without ever releasing the first Apply. The worker must observe the cancel.
	time.Sleep(50 * time.Millisecond)
	if err := coordinator.Abort(campaign.ID); err != nil {
		t.Fatalf("abort: %v", err)
	}

	sequence, err := coordinator.Wait(campaign.ID)
	if err == nil {
		t.Fatalf("expected canceled error from Wait, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if sequence.State != StepCanceled {
		t.Fatalf("sequence state = %s, want canceled", sequence.State)
	}

	applied, safed := executor.snapshot()
	// Only the first step should ever have been applied; the shower banks must
	// never be driven after abort.
	if len(applied) != 1 {
		t.Fatalf("applied steps = %v, want only the first step", applied)
	}
	if applied[0] != "seal-displacement-valve" {
		t.Fatalf("first applied step = %s, want seal-displacement-valve", applied[0])
	}
	// Every driven device must be returned to a safe state.
	if len(safed) != 1 || safed[0] != "seal-displacement-valve" {
		t.Fatalf("safed steps = %v, want only seal-displacement-valve", safed)
	}
}

// TestAbortBetweenStepsPropagates verifies that an abort landing cleanly between
// two steps still cancels the remaining sequence rather than running to
// completion.
func TestAbortBetweenStepsPropagates(t *testing.T) {
	executor := &MemoryExecutor{Delay: 5 * time.Millisecond, Failures: map[string]error{}}
	coordinator := NewCoordinator(executor, time.Now)

	campaign := model.Campaign{ID: uuid.New(), Epoch: 1}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if _, err := coordinator.Start(ctx, campaign, testSteps()); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := coordinator.Abort(campaign.ID); err != nil {
		t.Fatalf("abort: %v", err)
	}
	sequence, err := coordinator.Wait(campaign.ID)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if sequence.State != StepCanceled {
		t.Fatalf("sequence state = %s, want canceled", sequence.State)
	}
	// The whole point of abort propagation: the sequence must not have run to
	// completion. Some steps may have completed before the cancel landed, but
	// at least the tail must remain un-succeeded.
	succeeded := 0
	for _, step := range sequence.Steps {
		if step.State == StepSucceeded {
			succeeded++
		}
	}
	if succeeded == len(sequence.Steps) {
		t.Fatalf("abort did not stop the sequence: all %d steps succeeded", succeeded)
	}
}

// TestStartDetachedFromRequestContext confirms the wash survives its starting
// request being canceled (the original reason for WithoutCancel) while still
// honoring an explicit Coordinator.Abort.
func TestStartDetachedFromRequestContext(t *testing.T) {
	executor := &MemoryExecutor{Delay: 2 * time.Millisecond, Failures: map[string]error{}}
	coordinator := NewCoordinator(executor, time.Now)

	campaign := model.Campaign{ID: uuid.New(), Epoch: 1}
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := coordinator.Start(ctx, campaign, testSteps()); err != nil {
		t.Fatalf("start: %v", err)
	}
	cancel() // cancel the request, not the wash

	sequence, err := coordinator.Wait(campaign.ID)
	if err != nil {
		t.Fatalf("wait: %v", err)
	}
	if sequence.State != StepSucceeded {
		t.Fatalf("sequence state = %s, want succeeded", sequence.State)
	}
}
