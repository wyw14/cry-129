package blow

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
)

type TankState string

const (
	TankIdle      TankState = "idle"
	TankReserved  TankState = "reserved"
	TankReceiving TankState = "receiving"
	TankSettling  TankState = "settling"
)

type Tank struct {
	ID         uuid.UUID       `json:"id"`
	Name       string          `json:"name"`
	Capacity   float64         `json:"capacity"`
	Received   float64         `json:"received"`
	Owner      uuid.UUID       `json:"owner"`
	Lease      interlock.Lease `json:"lease"`
	State      TankState       `json:"state"`
	OwnerEpoch uint64          `json:"owner_epoch"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func NewTank(name string, capacity float64, now time.Time) (Tank, error) {
	if name == "" || capacity <= 0 {
		return Tank{}, fmt.Errorf("tank name and capacity are required")
	}
	return Tank{ID: uuid.New(), Name: name, Capacity: capacity, State: TankIdle, UpdatedAt: now.UTC()}, nil
}

func (t Tank) Reserve(owner uuid.UUID, epoch uint64, lease interlock.Lease, now time.Time) (Tank, error) {
	if t.State != TankIdle && t.Owner != owner {
		return Tank{}, fmt.Errorf("tank %s is not idle", t.Name)
	}
	if lease.Owner != owner || lease.Epoch != epoch || lease.Resource != t.Name {
		return Tank{}, fmt.Errorf("tank lease does not match reservation")
	}
	t.Owner = owner
	t.OwnerEpoch = epoch
	t.Lease = lease
	t.State = TankReserved
	t.UpdatedAt = now.UTC()
	return t, nil
}

func (t Tank) Begin(now time.Time) (Tank, error) {
	if t.State != TankReserved || t.Owner == uuid.Nil {
		return Tank{}, fmt.Errorf("tank is not reserved")
	}
	t.State = TankReceiving
	t.UpdatedAt = now.UTC()
	return t, nil
}

func (t Tank) Receive(amount float64, now time.Time) (Tank, error) {
	if t.State != TankReceiving || amount <= 0 {
		return Tank{}, fmt.Errorf("tank cannot receive amount")
	}
	if t.Received+amount > t.Capacity {
		return Tank{}, fmt.Errorf("tank capacity exceeded")
	}
	t.Received += amount
	t.UpdatedAt = now.UTC()
	return t, nil
}

func (t Tank) Complete(now time.Time) (Tank, error) {
	if t.State != TankReceiving || t.Received <= 0 {
		return Tank{}, fmt.Errorf("tank has no active transfer")
	}
	t.State = TankSettling
	t.UpdatedAt = now.UTC()
	return t, nil
}

func (t Tank) Reset(now time.Time) Tank {
	t.Owner = uuid.Nil
	t.OwnerEpoch = 0
	t.Lease = interlock.Lease{}
	t.Received = 0
	t.State = TankIdle
	t.UpdatedAt = now.UTC()
	return t
}
