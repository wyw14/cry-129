package liquor

import (
	"fmt"

	"github.com/google/uuid"
)

type RecoveryState struct {
	Routes []Route `json:"routes"`
}

func (c *Coordinator) Snapshot() RecoveryState {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := RecoveryState{Routes: make([]Route, 0, len(c.routes))}
	for _, route := range c.routes {
		state.Routes = append(state.Routes, route)
	}
	return state
}

func (c *Coordinator) Restore(state RecoveryState) error {
	routes := make(map[uuid.UUID]Route, len(state.Routes))
	for _, route := range state.Routes {
		if route.CampaignID == uuid.Nil || route.Epoch == 0 {
			return fmt.Errorf("liquor recovery route is invalid")
		}
		if route.State != RouteStable {
			route.State = RouteFailed
			route.Failure = "route transition interrupted by restart"
		}
		routes[route.CampaignID] = route
	}
	c.mu.Lock()
	c.routes = routes
	c.mu.Unlock()
	return nil
}
