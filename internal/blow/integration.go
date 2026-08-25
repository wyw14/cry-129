package blow

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/journal"
)

func (c *Coordinator) Begin(name string, campaignID uuid.UUID) (Tank, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tank, ok := c.tanks[name]
	if !ok || tank.Owner != campaignID {
		return Tank{}, fmt.Errorf("campaign does not own tank %s", name)
	}
	started, err := tank.Begin(c.now())
	if err != nil {
		return Tank{}, err
	}
	c.tanks[name] = started
	return started, nil
}

func (c *Coordinator) Receive(name string, campaignID uuid.UUID, amount float64) (Tank, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tank, ok := c.tanks[name]
	if !ok || tank.Owner != campaignID {
		return Tank{}, fmt.Errorf("campaign does not own tank %s", name)
	}
	updated, err := tank.Receive(amount, c.now())
	if err != nil {
		return Tank{}, err
	}
	c.tanks[name] = updated
	return updated, nil
}

func (c *Coordinator) Complete(name string, campaignID uuid.UUID) (Tank, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tank, ok := c.tanks[name]
	if !ok || tank.Owner != campaignID {
		return Tank{}, fmt.Errorf("campaign does not own tank %s", name)
	}
	completed, err := tank.Complete(c.now())
	if err != nil {
		return Tank{}, err
	}
	if c.journal != nil {
		event, eventErr := journal.NewEvent("blow.tank_handover", campaignID, uuid.New(), completed, c.now())
		if eventErr != nil {
			return Tank{}, eventErr
		}
		if _, appendErr := c.journal.Append(event); appendErr != nil {
			return Tank{}, appendErr
		}
	}
	c.tanks[name] = completed
	return completed, nil
}

func (c *Coordinator) Reset(name string, campaignID uuid.UUID) (Tank, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tank, ok := c.tanks[name]
	if !ok || tank.Owner != campaignID {
		return Tank{}, fmt.Errorf("campaign does not own tank %s", name)
	}
	if tank.State != TankSettling {
		return Tank{}, fmt.Errorf("tank %s is not ready to reset", name)
	}
	if err := c.arbiter.Release(name, campaignID, tank.Lease.ID); err != nil {
		return Tank{}, err
	}
	reset := tank.Reset(c.now())
	c.tanks[name] = reset
	return reset, nil
}
