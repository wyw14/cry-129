package washer

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

type execution struct {
	cancel   context.CancelFunc
	done     chan struct{}
	sequence Sequence
	err      error
}

type Coordinator struct {
	mu         sync.Mutex
	executions map[uuid.UUID]*execution
	executor   Executor
	now        func() time.Time
}

func NewCoordinator(executor Executor, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{executions: map[uuid.UUID]*execution{}, executor: executor, now: now}
}

func (c *Coordinator) Start(ctx context.Context, campaign model.Campaign, steps []Step) (Sequence, error) {
	c.mu.Lock()
	if _, exists := c.executions[campaign.ID]; exists {
		c.mu.Unlock()
		return Sequence{}, fmt.Errorf("wash sequence already exists for campaign")
	}
	sequence, err := NewSequence(campaign.ID, campaign.Epoch, steps, c.now())
	if err != nil {
		c.mu.Unlock()
		return Sequence{}, err
	}
	// The wash sequence outlives the request that started it, so detach from
	// the caller's cancellation chain while keeping a private cancel handle.
	// Abort relies on this handle to propagate campaign shutdown into the
	// worker; a no-op here would leave shower banks cycling a retired batch.
	workerContext, cancel := context.WithCancel(context.WithoutCancel(ctx))
	work := &execution{cancel: cancel, done: make(chan struct{}), sequence: sequence}
	c.executions[campaign.ID] = work
	c.mu.Unlock()
	go func() {
		result, runErr := Run(workerContext, sequence, c.executor, c.now)
		c.mu.Lock()
		work.sequence = result
		work.err = runErr
		close(work.done)
		c.mu.Unlock()
	}()
	return sequence, nil
}

func (c *Coordinator) Abort(campaignID uuid.UUID) error {
	c.mu.Lock()
	work, ok := c.executions[campaignID]
	if !ok {
		c.mu.Unlock()
		return fmt.Errorf("wash sequence does not exist")
	}
	work.cancel()
	c.mu.Unlock()
	return nil
}

func (c *Coordinator) Wait(campaignID uuid.UUID) (Sequence, error) {
	c.mu.Lock()
	work, ok := c.executions[campaignID]
	if !ok {
		c.mu.Unlock()
		return Sequence{}, fmt.Errorf("wash sequence does not exist")
	}
	done := work.done
	c.mu.Unlock()
	<-done
	c.mu.Lock()
	defer c.mu.Unlock()
	return work.sequence.Clone(), work.err
}

func (c *Coordinator) State(campaignID uuid.UUID) (Sequence, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	work, ok := c.executions[campaignID]
	if !ok {
		return Sequence{}, false
	}
	return work.sequence.Clone(), true
}
