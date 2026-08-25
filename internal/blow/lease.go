package blow

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/journal"
)

func (c *Coordinator) Acquire(name string, campaignID uuid.UUID, epoch uint64) (Tank, error) {
	// Arbitrate on the physical tank name. Two campaigns that finish cooking
	// at the same time share the blow tank, so the tank itself is the
	// contended resource — not campaign-scoped keys. The campaign that fails
	// to win the slot must wait and must not release pulp, so Acquire keeps
	// the coordinator lock across the idle check, lease acquisition, and
	// reservation so a loser cannot observe a momentarily-idle tank and
	// reserve it underneath the winner.
	c.mu.Lock()
	defer c.mu.Unlock()
	tank, ok := c.tanks[name]
	if !ok {
		return Tank{}, fmt.Errorf("tank %s does not exist", name)
	}
	if tank.State != TankIdle && tank.Owner != campaignID {
		return Tank{}, fmt.Errorf("tank %s is held by another campaign", name)
	}
	lease, err := c.arbiter.Acquire(name, campaignID, epoch, 10*time.Minute)
	if err != nil {
		return Tank{}, err
	}
	lease.Resource = name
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
