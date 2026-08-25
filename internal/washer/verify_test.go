package washer

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

func TestCampaignAbortStopsWashSequenceWorkers(t *testing.T) {
	executor := &gatedExecutor{started: make(chan struct{}), release: make(chan struct{})}
	coordinator := NewCoordinator(executor, nil)
	campaign := model.Campaign{ID: uuid.New(), Epoch: 1}
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := coordinator.Start(ctx, campaign, []Step{{Name: "first", Device: "D1"}, {Name: "second", Device: "D2"}}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-executor.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}
	cancel()
	if err := coordinator.Abort(campaign.ID); err != nil {
		t.Fatal(err)
	}
	close(executor.release)
	sequence, err := coordinator.Wait(campaign.ID)
	if err != context.Canceled || sequence.State == StepSucceeded {
		t.Fatalf("sequence = %#v, err = %v", sequence, err)
	}
}

type gatedExecutor struct {
	started chan struct{}
	release chan struct{}
}

func (e *gatedExecutor) Apply(ctx context.Context, step Step) error {
	select {
	case <-e.started:
	default:
		close(e.started)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-e.release:
		return nil
	}
}

func (e *gatedExecutor) Safe(context.Context, Step) error { return nil }
