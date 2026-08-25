package digester

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

type State string

const (
	StateIdle      State = "idle"
	StateCharging  State = "charging"
	StateCooking   State = "cooking"
	StateQualified State = "qualified"
	StateBlowing   State = "blowing"
	StateComplete  State = "complete"
	StateFailed    State = "failed"
)

type Digester struct {
	ID         uuid.UUID            `json:"id"`
	Name       string               `json:"name"`
	CampaignID uuid.UUID            `json:"campaign_id"`
	IntervalID uuid.UUID            `json:"interval_id"`
	State      State                `json:"state"`
	Profile    model.ProcessProfile `json:"profile"`
	BlowTank   string               `json:"blow_tank"`
	Epoch      uint64               `json:"epoch"`
	UpdatedAt  time.Time            `json:"updated_at"`
	Failure    string               `json:"failure,omitempty"`
}

func New(name string, now time.Time) (Digester, error) {
	if name == "" {
		return Digester{}, fmt.Errorf("digester name is required")
	}
	return Digester{ID: uuid.New(), Name: name, State: StateIdle, UpdatedAt: now.UTC()}, nil
}

func (d Digester) Assign(campaign model.Campaign, now time.Time) (Digester, error) {
	if d.State != StateIdle && d.State != StateComplete {
		return Digester{}, fmt.Errorf("digester %s is busy", d.Name)
	}
	d.CampaignID = campaign.ID
	d.IntervalID = campaign.Interval.ID
	d.State = StateCharging
	d.Epoch++
	d.Profile = model.ProcessProfile{}
	d.BlowTank = ""
	d.Failure = ""
	d.UpdatedAt = now.UTC()
	return d, nil
}

func (d Digester) StartCook(now time.Time) (Digester, error) {
	if d.State != StateCharging {
		return Digester{}, fmt.Errorf("digester %s is not charged", d.Name)
	}
	d.State = StateCooking
	d.UpdatedAt = now.UTC()
	return d, nil
}

func (d Digester) Qualify(profile model.ProcessProfile, now time.Time) (Digester, error) {
	if d.State != StateCooking || profile.CampaignID != d.CampaignID || !profile.Complete() {
		return Digester{}, fmt.Errorf("digester profile cannot qualify current campaign")
	}
	d.Profile = profile
	d.State = StateQualified
	d.UpdatedAt = now.UTC()
	return d, nil
}

func (d Digester) BeginBlow(tank string, now time.Time) (Digester, error) {
	if d.State != StateQualified || tank == "" {
		return Digester{}, fmt.Errorf("digester is not ready to blow")
	}
	d.State = StateBlowing
	d.BlowTank = tank
	d.UpdatedAt = now.UTC()
	return d, nil
}

func (d Digester) Complete(now time.Time) (Digester, error) {
	if d.State != StateBlowing {
		return Digester{}, fmt.Errorf("digester is not blowing")
	}
	d.State = StateComplete
	d.UpdatedAt = now.UTC()
	return d, nil
}

func (d Digester) Fail(reason string, now time.Time) Digester {
	d.State = StateFailed
	d.Failure = reason
	d.UpdatedAt = now.UTC()
	return d
}
