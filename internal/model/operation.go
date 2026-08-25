package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type OperationState string

const (
	OperationPending   OperationState = "pending"
	OperationRunning   OperationState = "running"
	OperationSucceeded OperationState = "succeeded"
	OperationFailed    OperationState = "failed"
)

type Operation struct {
	ID         uuid.UUID         `json:"id"`
	Kind       string            `json:"kind"`
	CampaignID uuid.UUID         `json:"campaign_id"`
	State      OperationState    `json:"state"`
	StartedAt  time.Time         `json:"started_at"`
	FinishedAt *time.Time        `json:"finished_at,omitempty"`
	Error      string            `json:"error,omitempty"`
	Details    map[string]string `json:"details"`
}

func NewOperation(kind string, campaignID uuid.UUID, now time.Time) (Operation, error) {
	if kind == "" || campaignID == uuid.Nil {
		return Operation{}, fmt.Errorf("operation kind and campaign are required")
	}
	return Operation{
		ID:         uuid.New(),
		Kind:       kind,
		CampaignID: campaignID,
		State:      OperationPending,
		StartedAt:  now.UTC(),
		Details:    map[string]string{},
	}, nil
}

func (o Operation) Clone() Operation {
	copy := o
	copy.Details = make(map[string]string, len(o.Details))
	for key, value := range o.Details {
		copy.Details[key] = value
	}
	return copy
}

func (o Operation) Start() (Operation, error) {
	if o.State != OperationPending {
		return Operation{}, fmt.Errorf("operation %s is not pending", o.ID)
	}
	copy := o.Clone()
	copy.State = OperationRunning
	return copy, nil
}

func (o Operation) Finish(err error, now time.Time) (Operation, error) {
	if o.State != OperationRunning && o.State != OperationPending {
		return Operation{}, fmt.Errorf("operation %s is already terminal", o.ID)
	}
	copy := o.Clone()
	finished := now.UTC()
	copy.FinishedAt = &finished
	if err != nil {
		copy.State = OperationFailed
		copy.Error = err.Error()
	} else {
		copy.State = OperationSucceeded
	}
	return copy, nil
}

type Incident struct {
	ID         uuid.UUID  `json:"id"`
	CampaignID uuid.UUID  `json:"campaign_id"`
	Component  string     `json:"component"`
	Severity   string     `json:"severity"`
	Message    string     `json:"message"`
	ObservedAt time.Time  `json:"observed_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

func NewIncident(campaignID uuid.UUID, component, severity, message string, now time.Time) Incident {
	return Incident{
		ID:         uuid.New(),
		CampaignID: campaignID,
		Component:  component,
		Severity:   severity,
		Message:    message,
		ObservedAt: now.UTC(),
	}
}

func (i Incident) Resolve(now time.Time) Incident {
	copy := i
	resolved := now.UTC()
	copy.ResolvedAt = &resolved
	return copy
}
