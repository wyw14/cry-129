package bleach

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Coordinator struct {
	mu      sync.Mutex
	recipes map[uuid.UUID]Recipe
	runs    map[uuid.UUID]Run
	now     func() time.Time
}

func NewCoordinator(now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{recipes: map[uuid.UUID]Recipe{}, runs: map[uuid.UUID]Run{}, now: now}
}
