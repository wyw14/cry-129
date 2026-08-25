package liquor

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Direction string

const (
	DirectionFiber    Direction = "fiber"
	DirectionRecovery Direction = "recovery"
	DirectionDrain    Direction = "drain"
)

type RouteState string

const (
	RouteStable     RouteState = "stable"
	RouteIsolating  RouteState = "isolating"
	RouteConnecting RouteState = "connecting"
	RouteFailed     RouteState = "failed"
)

type Route struct {
	ID             uuid.UUID  `json:"id"`
	CampaignID     uuid.UUID  `json:"campaign_id"`
	IntervalID     uuid.UUID  `json:"interval_id"`
	Direction      Direction  `json:"direction"`
	Requested      Direction  `json:"requested"`
	Epoch          uint64     `json:"epoch"`
	State          RouteState `json:"state"`
	SourceValve    string     `json:"source_valve"`
	RecoveryValve  string     `json:"recovery_valve"`
	PressureStable bool       `json:"pressure_stable"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Failure        string     `json:"failure,omitempty"`
}

func NewRoute(campaignID, intervalID uuid.UUID, sourceValve, recoveryValve string, now time.Time) (Route, error) {
	if campaignID == uuid.Nil || intervalID == uuid.Nil || sourceValve == "" || recoveryValve == "" {
		return Route{}, fmt.Errorf("liquor route identity is incomplete")
	}
	return Route{
		ID:            uuid.New(),
		CampaignID:    campaignID,
		IntervalID:    intervalID,
		Direction:     DirectionFiber,
		Requested:     DirectionFiber,
		Epoch:         1,
		State:         RouteStable,
		SourceValve:   sourceValve,
		RecoveryValve: recoveryValve,
		UpdatedAt:     now.UTC(),
	}, nil
}

func (r Route) Request(direction Direction, now time.Time) (Route, error) {
	if r.State != RouteStable || direction == r.Direction {
		return Route{}, fmt.Errorf("liquor route cannot change direction")
	}
	r.Epoch++
	r.Requested = direction
	r.State = RouteIsolating
	r.PressureStable = false
	r.UpdatedAt = now.UTC()
	return r, nil
}

func (r Route) MarkIsolated(pressureStable bool, now time.Time) (Route, error) {
	if r.State != RouteIsolating || !pressureStable {
		return Route{}, fmt.Errorf("liquor source path is not safely isolated")
	}
	r.PressureStable = true
	r.State = RouteConnecting
	r.UpdatedAt = now.UTC()
	return r, nil
}

func (r Route) Connect(now time.Time) (Route, error) {
	if r.State != RouteConnecting && r.State != RouteIsolating {
		return Route{}, fmt.Errorf("liquor route cannot connect before isolation")
	}
	r.Direction = r.Requested
	r.State = RouteStable
	r.UpdatedAt = now.UTC()
	return r, nil
}

func (r Route) Fail(reason string, now time.Time) Route {
	r.State = RouteFailed
	r.Failure = reason
	r.UpdatedAt = now.UTC()
	return r
}
