package digester

import (
	"fmt"
)

func (c *Coordinator) BeginBlow(name, tankName string) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	if !ok {
		return Digester{}, fmt.Errorf("digester %s does not exist", name)
	}
	tank, err := c.blow.Acquire(tankName, digester.CampaignID, digester.Epoch)
	if err != nil {
		return Digester{}, err
	}
	if _, err := c.blow.Begin(tankName, digester.CampaignID); err != nil {
		return Digester{}, err
	}
	blowing, err := digester.BeginBlow(tank.Name, c.now())
	if err != nil {
		return Digester{}, err
	}
	c.digesters[name] = blowing
	return blowing, nil
}

func (c *Coordinator) Transfer(name string, amount float64) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	if !ok || digester.State != StateBlowing {
		return Digester{}, fmt.Errorf("digester %s is not blowing", name)
	}
	if _, err := c.blow.Receive(digester.BlowTank, digester.CampaignID, amount); err != nil {
		return Digester{}, err
	}
	return digester, nil
}

func (c *Coordinator) CompleteBlow(name string) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	if !ok || digester.State != StateBlowing {
		return Digester{}, fmt.Errorf("digester %s is not blowing", name)
	}
	if _, err := c.blow.Complete(digester.BlowTank, digester.CampaignID); err != nil {
		return Digester{}, err
	}
	completed, err := digester.Complete(c.now())
	if err != nil {
		return Digester{}, err
	}
	c.digesters[name] = completed
	return completed, nil
}
