package liquor

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/journal"
	"pulpflow/internal/model"
)

func (c *Coordinator) Prepare(campaign model.Campaign, sourceValve, recoveryValve string) (Route, error) {
	route, err := NewRoute(campaign.ID, campaign.Interval.ID, sourceValve, recoveryValve, c.now())
	if err != nil {
		return Route{}, err
	}
	c.mu.Lock()
	c.routes[campaign.ID] = route
	c.mu.Unlock()
	return route, nil
}

func (c *Coordinator) Request(campaignID uuid.UUID, direction Direction) (Route, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	route, ok := c.routes[campaignID]
	if !ok {
		return Route{}, fmt.Errorf("liquor route does not exist")
	}
	updated, err := route.Request(direction, c.now())
	if err != nil {
		return Route{}, err
	}
	if c.journal != nil {
		event, eventErr := journal.NewEvent("liquor.route_requested", campaignID, uuid.New(), updated, c.now())
		if eventErr != nil {
			return Route{}, eventErr
		}
		if _, appendErr := c.journal.Append(event); appendErr != nil {
			return Route{}, appendErr
		}
	}
	c.routes[campaignID] = updated
	return updated, nil
}
