package blow

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/journal"
)

func (c *Coordinator) Acquire(name string, campaignID uuid.UUID, epoch uint64) (Tank, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tank, ok := c.tanks[name]
	if !ok {
		return Tank{}, fmt.Errorf("tank %s does not exist", name)
	}
	lease, err := c.arbiter.Acquire(name, campaignID, epoch, 10*time.Minute)
	if err != nil {
		return Tank{}, err
	}
	reserved, err := tank.Reserve(campaignID, epoch, lease, c.now())
	if err != nil {
		c.arbiter.Release(name, campaignID, lease.ID)
		return Tank{}, err
	}
	if c.journal != nil {
		event, eventErr := journal.NewEvent("blow.tank_reserved", campaignID, uuid.New(), reserved, c.now())
		if eventErr != nil {
			c.arbiter.Release(name, campaignID, lease.ID)
			return Tank{}, eventErr
		}
		if _, appendErr := c.journal.Append(event); appendErr != nil {
			c.arbiter.Release(name, campaignID, lease.ID)
			return Tank{}, appendErr
		}
	}
	c.tanks[name] = reserved
	return reserved, nil
}
