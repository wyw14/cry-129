package washer

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type StepState string

const (
	StepWaiting   StepState = "waiting"
	StepRunning   StepState = "running"
	StepSucceeded StepState = "succeeded"
	StepFailed    StepState = "failed"
	StepCanceled  StepState = "canceled"
)

type Step struct {
	Name       string    `json:"name"`
	Device     string    `json:"device"`
	Target     string    `json:"target"`
	State      StepState `json:"state"`
	StartedAt  time.Time `json:"started_at,omitempty"`
	FinishedAt time.Time `json:"finished_at,omitempty"`
	Error      string    `json:"error,omitempty"`
}

type Sequence struct {
	ID          uuid.UUID `json:"id"`
	CampaignID  uuid.UUID `json:"campaign_id"`
	Epoch       uint64    `json:"epoch"`
	Steps       []Step    `json:"steps"`
	Current     int       `json:"current"`
	State       StepState `json:"state"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

func NewSequence(campaignID uuid.UUID, epoch uint64, steps []Step, now time.Time) (Sequence, error) {
	if campaignID == uuid.Nil || epoch == 0 || len(steps) == 0 {
		return Sequence{}, fmt.Errorf("wash sequence identity and steps are required")
	}
	copy := append([]Step(nil), steps...)
	for index := range copy {
		if copy[index].Name == "" || copy[index].Device == "" {
			return Sequence{}, fmt.Errorf("wash step identity is required")
		}
		copy[index].State = StepWaiting
	}
	return Sequence{ID: uuid.New(), CampaignID: campaignID, Epoch: epoch, Steps: copy, State: StepWaiting, StartedAt: now.UTC()}, nil
}

func (s Sequence) Clone() Sequence {
	s.Steps = append([]Step(nil), s.Steps...)
	return s
}

func (s Sequence) CurrentStep() (Step, bool) {
	if s.Current < 0 || s.Current >= len(s.Steps) {
		return Step{}, false
	}
	return s.Steps[s.Current], true
}

func (s Sequence) FailCurrent(err error, now time.Time) Sequence {
	copy := s.Clone()
	if copy.Current >= 0 && copy.Current < len(copy.Steps) {
		copy.Steps[copy.Current].State = StepFailed
		copy.Steps[copy.Current].Error = err.Error()
		copy.Steps[copy.Current].FinishedAt = now.UTC()
	}
	copy.State = StepFailed
	copy.CompletedAt = now.UTC()
	return copy
}

func (s Sequence) Cancel(now time.Time) Sequence {
	copy := s.Clone()
	copy.State = StepCanceled
	copy.CompletedAt = now.UTC()
	for index := copy.Current; index < len(copy.Steps); index++ {
		if copy.Steps[index].State == StepWaiting || copy.Steps[index].State == StepRunning {
			copy.Steps[index].State = StepCanceled
			copy.Steps[index].FinishedAt = now.UTC()
		}
	}
	return copy
}
