package interlock

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Lease struct {
	ID         uuid.UUID `json:"id"`
	Resource   string    `json:"resource"`
	Owner      uuid.UUID `json:"owner"`
	Epoch      uint64    `json:"epoch"`
	AcquiredAt time.Time `json:"acquired_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

func (l Lease) Active(now time.Time) bool {
	return l.ID != uuid.Nil && now.Before(l.ExpiresAt)
}

type Arbiter struct {
	mu     sync.Mutex
	leases map[string]Lease
	now    func() time.Time
}

func NewArbiter(now func() time.Time) *Arbiter {
	if now == nil {
		now = time.Now
	}
	return &Arbiter{leases: map[string]Lease{}, now: now}
}

func (a *Arbiter) Acquire(resource string, owner uuid.UUID, epoch uint64, duration time.Duration) (Lease, error) {
	if resource == "" || owner == uuid.Nil || epoch == 0 || duration <= 0 {
		return Lease{}, fmt.Errorf("invalid lease request")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now().UTC()
	current, exists := a.leases[resource]
	if exists && current.Active(now) && current.Owner != owner {
		return Lease{}, fmt.Errorf("resource %s is held by %s", resource, current.Owner)
	}
	if exists && current.Owner == owner && epoch < current.Epoch {
		return Lease{}, fmt.Errorf("lease epoch %d is stale", epoch)
	}
	lease := Lease{
		ID:         uuid.New(),
		Resource:   resource,
		Owner:      owner,
		Epoch:      epoch,
		AcquiredAt: now,
		ExpiresAt:  now.Add(duration),
	}
	a.leases[resource] = lease
	return lease, nil
}

func (a *Arbiter) Release(resource string, owner uuid.UUID, leaseID uuid.UUID) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	current, exists := a.leases[resource]
	if !exists {
		return fmt.Errorf("resource %s is not leased", resource)
	}
	if current.Owner != owner || current.ID != leaseID {
		return fmt.Errorf("lease ownership mismatch for %s", resource)
	}
	delete(a.leases, resource)
	return nil
}

func (a *Arbiter) Current(resource string) (Lease, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	lease, ok := a.leases[resource]
	if ok && !lease.Active(a.now()) {
		delete(a.leases, resource)
		return Lease{}, false
	}
	return lease, ok
}

func (a *Arbiter) Restore(leases []Lease) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	restored := map[string]Lease{}
	for _, lease := range leases {
		if lease.Resource == "" || lease.Owner == uuid.Nil || lease.ID == uuid.Nil {
			return fmt.Errorf("restored lease is invalid")
		}
		if current, exists := restored[lease.Resource]; exists && current.Owner != lease.Owner {
			return fmt.Errorf("duplicate restored resource %s", lease.Resource)
		}
		restored[lease.Resource] = lease
	}
	a.leases = restored
	return nil
}
