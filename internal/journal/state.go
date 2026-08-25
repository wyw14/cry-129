package journal

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID         uuid.UUID       `json:"id"`
	Sequence   uint64          `json:"sequence"`
	Kind       string          `json:"kind"`
	CampaignID uuid.UUID       `json:"campaign_id"`
	Operation  uuid.UUID       `json:"operation_id"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

func NewEvent(kind string, campaignID, operationID uuid.UUID, value any, now time.Time) (Event, error) {
	if kind == "" || campaignID == uuid.Nil {
		return Event{}, fmt.Errorf("event kind and campaign are required")
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return Event{}, fmt.Errorf("marshal event payload: %w", err)
	}
	return Event{
		ID:         uuid.New(),
		Kind:       kind,
		CampaignID: campaignID,
		Operation:  operationID,
		OccurredAt: now.UTC(),
		Payload:    payload,
	}, nil
}

func (e Event) Decode(target any) error {
	if len(e.Payload) == 0 {
		return fmt.Errorf("event %s has no payload", e.ID)
	}
	if err := json.Unmarshal(e.Payload, target); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	return nil
}

type Snapshot struct {
	Version   uint64          `json:"version"`
	SavedAt   time.Time       `json:"saved_at"`
	Payload   json.RawMessage `json:"payload"`
	LastEvent uint64          `json:"last_event"`
}

func NewSnapshot(version, lastEvent uint64, value any, now time.Time) (Snapshot, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return Snapshot{}, fmt.Errorf("marshal snapshot: %w", err)
	}
	return Snapshot{
		Version:   version,
		SavedAt:   now.UTC(),
		Payload:   payload,
		LastEvent: lastEvent,
	}, nil
}

func (s Snapshot) Decode(target any) error {
	if len(s.Payload) == 0 {
		return fmt.Errorf("snapshot has no payload")
	}
	return json.Unmarshal(s.Payload, target)
}
