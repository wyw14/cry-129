package digester

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/blow"
	"pulpflow/internal/journal"
	"pulpflow/internal/model"
)

type Coordinator struct {
	mu        sync.Mutex
	digesters map[string]Digester
	blow      *blow.Coordinator
	journal   *journal.Store
	now       func() time.Time
}

func NewCoordinator(blowCoordinator *blow.Coordinator, store *journal.Store, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{digesters: map[string]Digester{}, blow: blowCoordinator, journal: store, now: now}
}

func (c *Coordinator) Add(name string) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.digesters[name]; exists {
		return Digester{}, fmt.Errorf("digester %s already exists", name)
	}
	digester, err := New(name, c.now())
	if err != nil {
		return Digester{}, err
	}
	c.digesters[name] = digester
	return digester, nil
}

func (c *Coordinator) Assign(name string, campaign model.Campaign) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	if !ok {
		return Digester{}, fmt.Errorf("digester %s does not exist", name)
	}
	assigned, err := digester.Assign(campaign, c.now())
	if err != nil {
		return Digester{}, err
	}
	c.digesters[name] = assigned
	return assigned, nil
}

func (c *Coordinator) StartCook(name string) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	if !ok {
		return Digester{}, fmt.Errorf("digester %s does not exist", name)
	}
	started, err := digester.StartCook(c.now())
	if err != nil {
		return Digester{}, err
	}
	c.digesters[name] = started
	return started, nil
}

func (c *Coordinator) CompleteCook(name string, profile model.ProcessProfile) (Digester, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	if !ok {
		return Digester{}, fmt.Errorf("digester %s does not exist", name)
	}
	if c.journal != nil {
		event, eventErr := journal.NewEvent("digester.profile_completed", digester.CampaignID, uuid.New(), profile, c.now())
		if eventErr != nil {
			return Digester{}, eventErr
		}
		if _, appendErr := c.journal.Append(event); appendErr != nil {
			return Digester{}, appendErr
		}
	}
	qualified, err := digester.Qualify(profile, c.now())
	if err != nil {
		return Digester{}, err
	}
	c.digesters[name] = qualified
	return qualified, nil
}

func (c *Coordinator) State(name string) (Digester, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	digester, ok := c.digesters[name]
	return digester, ok
}
