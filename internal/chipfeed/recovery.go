package chipfeed

import (
	"fmt"

	"github.com/google/uuid"
)

type RecoveryState struct {
	Feeds []State `json:"feeds"`
}

func (c *Coordinator) Snapshot() RecoveryState {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := RecoveryState{Feeds: make([]State, 0, len(c.states))}
	for _, state := range c.states {
		result.Feeds = append(result.Feeds, state)
	}
	return result
}

func (c *Coordinator) Restore(recovery RecoveryState) error {
	states := make(map[uuid.UUID]State, len(recovery.Feeds))
	for _, state := range recovery.Feeds {
		if state.CampaignID == uuid.Nil || state.Epoch == 0 {
			return fmt.Errorf("chip feed recovery state is invalid")
		}
		if _, exists := states[state.CampaignID]; exists {
			return fmt.Errorf("duplicate chip feed campaign %s", state.CampaignID)
		}
		if state.Feeding {
			state.Feeding = false
			state.Rate = 0
			state.StopProof = StopProof{}
			state.Epoch++
		}
		states[state.CampaignID] = state
	}
	c.mu.Lock()
	c.states = states
	c.mu.Unlock()
	return nil
}
