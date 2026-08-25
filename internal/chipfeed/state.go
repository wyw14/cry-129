package chipfeed

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type State struct {
	CampaignID uuid.UUID `json:"campaign_id"`
	Line       string    `json:"line"`
	Epoch      uint64    `json:"epoch"`
	Conveyor   string    `json:"conveyor"`
	Feeding    bool      `json:"feeding"`
	Rate       float64   `json:"rate"`
	StopProof  StopProof `json:"stop_proof"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type StopProof struct {
	CommandID  uuid.UUID `json:"command_id"`
	Epoch      uint64    `json:"epoch"`
	ZeroSpeed  bool      `json:"zero_speed"`
	ObservedAt time.Time `json:"observed_at"`
}

func NewState(campaignID uuid.UUID, line, conveyor string, now time.Time) (State, error) {
	if campaignID == uuid.Nil || line == "" || conveyor == "" {
		return State{}, fmt.Errorf("chip feed identity is incomplete")
	}
	return State{
		CampaignID: campaignID,
		Line:       line,
		Epoch:      1,
		Conveyor:   conveyor,
		UpdatedAt:  now.UTC(),
	}, nil
}

func (s State) Restart(now time.Time) State {
	s.Epoch++
	s.Feeding = false
	s.Rate = 0
	s.StopProof = StopProof{}
	s.UpdatedAt = now.UTC()
	return s
}

func (s State) RecordStop(commandID uuid.UUID, zeroSpeed bool, now time.Time) State {
	s.StopProof = StopProof{
		CommandID:  commandID,
		Epoch:      s.Epoch,
		ZeroSpeed:  zeroSpeed,
		ObservedAt: now.UTC(),
	}
	s.Feeding = false
	s.Rate = 0
	s.UpdatedAt = now.UTC()
	return s
}

func (s State) CanStart() bool {
	return s.StopProof.CommandID != uuid.Nil && s.StopProof.Epoch == s.Epoch && s.StopProof.ZeroSpeed
}

func (s State) Start(rate float64, now time.Time) (State, error) {
	if rate <= 0 {
		return State{}, fmt.Errorf("feed rate must be positive")
	}
	if !s.CanStart() {
		return State{}, fmt.Errorf("current epoch has no zero speed proof")
	}
	s.Feeding = true
	s.Rate = rate
	s.UpdatedAt = now.UTC()
	return s, nil
}
