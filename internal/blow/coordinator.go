package blow

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
	"pulpflow/internal/journal"
)

type Coordinator struct {
	mu      sync.Mutex
	tanks   map[string]Tank
	arbiter *interlock.Arbiter
	journal *journal.Store
	now     func() time.Time
}

func NewCoordinator(arbiter *interlock.Arbiter, store *journal.Store, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{tanks: map[string]Tank{}, arbiter: arbiter, journal: store, now: now}
}

func (c *Coordinator) AddTank(name string, capacity float64) (Tank, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.tanks[name]; exists {
		return Tank{}, fmt.Errorf("tank %s already exists", name)
	}
	tank, err := NewTank(name, capacity, c.now())
	if err != nil {
		return Tank{}, err
	}
	c.tanks[name] = tank
	return tank, nil
}

func (c *Coordinator) Tank(name string) (Tank, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tank, ok := c.tanks[name]
	return tank, ok
}

func (c *Coordinator) Tanks() []Tank {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := make([]Tank, 0, len(c.tanks))
	for _, tank := range c.tanks {
		result = append(result, tank)
	}
	return result
}

func (c *Coordinator) Owner(name string) (uuid.UUID, bool) {
	tank, ok := c.Tank(name)
	return tank.Owner, ok && tank.Owner != uuid.Nil
}
