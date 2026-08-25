package digester

import (
	"fmt"
)

type RecoveryState struct {
	Digesters []Digester `json:"digesters"`
}

func (c *Coordinator) Snapshot() RecoveryState {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := RecoveryState{Digesters: make([]Digester, 0, len(c.digesters))}
	for _, digester := range c.digesters {
		state.Digesters = append(state.Digesters, digester)
	}
	return state
}

func (c *Coordinator) Restore(state RecoveryState) error {
	restored := make(map[string]Digester, len(state.Digesters))
	for _, digester := range state.Digesters {
		if digester.Name == "" || digester.ID.String() == "00000000-0000-0000-0000-000000000000" {
			return fmt.Errorf("digester recovery state is invalid")
		}
		if _, exists := restored[digester.Name]; exists {
			return fmt.Errorf("duplicate digester %s", digester.Name)
		}
		restored[digester.Name] = digester
	}
	c.mu.Lock()
	c.digesters = restored
	c.mu.Unlock()
	return nil
}

func (c *Coordinator) Fail(name, reason string) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	if !ok {
		return Digester{}, fmt.Errorf("digester %s does not exist", name)
	}
	failed := digester.Fail(reason, c.now())
	c.digesters[name] = failed
	return failed, nil
}
