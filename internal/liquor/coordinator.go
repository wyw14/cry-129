package liquor

import (
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
	"pulpflow/internal/journal"
)

type Coordinator struct {
	mu      sync.Mutex
	routes  map[uuid.UUID]Route
	board   *interlock.Board
	journal *journal.Store
	now     func() time.Time
}

func NewCoordinator(board *interlock.Board, store *journal.Store, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{routes: map[uuid.UUID]Route{}, board: board, journal: store, now: now}
}

func (c *Coordinator) Route(campaignID uuid.UUID) (Route, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	route, ok := c.routes[campaignID]
	return route, ok
}
