package liquor

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
	"pulpflow/internal/quality"
)

func (c *Coordinator) Isolate(campaignID uuid.UUID, pressureStable bool) (Route, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	route, ok := c.routes[campaignID]
	if !ok {
		return Route{}, fmt.Errorf("liquor route does not exist")
	}
	if err := c.board.Record(interlock.Proof{Device: route.SourceValve, State: interlock.DeviceClosed, Epoch: route.Epoch, ObservedAt: c.now().UTC()}); err != nil {
		return Route{}, err
	}
	updated, err := route.MarkIsolated(pressureStable, c.now())
	if err != nil {
		return Route{}, err
	}
	c.routes[campaignID] = updated
	return updated, nil
}

func (c *Coordinator) Connect(campaignID uuid.UUID, release quality.Release) (Route, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	route, ok := c.routes[campaignID]
	if !ok {
		return Route{}, fmt.Errorf("liquor route does not exist")
	}
	if !release.ActiveFor(campaignID, route.IntervalID, release.RevisionID) {
		return Route{}, fmt.Errorf("quality release does not cover liquor route")
	}
	// The old branch must be isolated and the pressure stable (RouteConnecting)
	// before the recovery main can open. Validate the transition first so a
	// rejected connect never leaves the recovery valve recorded as open.
	updated, err := route.Connect(c.now())
	if err != nil {
		return Route{}, err
	}
	// Interlock safeguard: require the source valve to be closed before
	// recording the recovery valve open, then commit the route transition.
	if err := interlock.RequireClosedBeforeOpen(c.board, route.SourceValve, route.RecoveryValve, route.Epoch, c.now()); err != nil {
		return Route{}, err
	}
	c.routes[campaignID] = updated
	return updated, nil
}

func (c *Coordinator) Fail(campaignID uuid.UUID, reason string) (Route, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	route, ok := c.routes[campaignID]
	if !ok {
		return Route{}, fmt.Errorf("liquor route does not exist")
	}
	failed := route.Fail(reason, c.now())
	c.routes[campaignID] = failed
	return failed, nil
}
