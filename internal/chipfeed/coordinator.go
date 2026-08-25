package chipfeed

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
	"pulpflow/internal/model"
)

type Coordinator struct {
	mu     sync.Mutex
	states map[uuid.UUID]State
	board  *interlock.Board
	now    func() time.Time
}

func NewCoordinator(board *interlock.Board, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{states: map[uuid.UUID]State{}, board: board, now: now}
}

func (c *Coordinator) Prepare(campaign model.Campaign, conveyor string) (State, error) {
	state, err := NewState(campaign.ID, campaign.Line, conveyor, c.now())
	if err != nil {
		return State{}, err
	}
	c.mu.Lock()
	c.states[campaign.ID] = state
	c.mu.Unlock()
	return state, nil
}

func (c *Coordinator) Stop(campaignID uuid.UUID, commandID uuid.UUID, zeroSpeed bool) (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, ok := c.states[campaignID]
	if !ok {
		return State{}, fmt.Errorf("chip feed campaign %s is unknown", campaignID)
	}
	state = state.RecordStop(commandID, zeroSpeed, c.now())
	if c.board != nil {
		deviceState := interlock.DeviceRunning
		if zeroSpeed {
			deviceState = interlock.DeviceStopped
		}
		if err := c.board.Record(interlock.Proof{Device: state.Conveyor, State: deviceState, Epoch: state.Epoch, ObservedAt: c.now().UTC()}); err != nil {
			return State{}, err
		}
	}
	c.states[campaignID] = state
	return state, nil
}

func (c *Coordinator) Restart(campaignID uuid.UUID) (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, ok := c.states[campaignID]
	if !ok {
		return State{}, fmt.Errorf("chip feed campaign %s is unknown", campaignID)
	}
	state = state.Restart(c.now())
	c.states[campaignID] = state
	return state, nil
}

func (c *Coordinator) Start(campaignID uuid.UUID, rate float64) (State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, ok := c.states[campaignID]
	if !ok {
		return State{}, fmt.Errorf("chip feed campaign %s is unknown", campaignID)
	}
	if c.board != nil {
		proof, exists := c.board.Proof(state.Conveyor)
		if !exists || proof.State != interlock.DeviceStopped {
			return State{}, fmt.Errorf("conveyor %s lacks current stop proof", state.Conveyor)
		}
		// The interlock proof must also belong to this epoch; a stop record left
		// from the prior cycle must not satisfy the barrier while the conveyor
		// coasts down after restart.
		if !proof.ValidFor(state.Conveyor, state.Epoch, interlock.DeviceStopped) {
			return State{}, fmt.Errorf("conveyor %s stop proof is not for epoch %d", state.Conveyor, state.Epoch)
		}
	}
	started, err := state.Start(rate, c.now())
	if err != nil {
		return State{}, err
	}
	c.states[campaignID] = started
	return started, nil
}

func (c *Coordinator) State(campaignID uuid.UUID) (State, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, ok := c.states[campaignID]
	return state, ok
}
