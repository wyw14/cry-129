package campaign

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/journal"
	"pulpflow/internal/model"
)

type recoveredState struct {
	Campaigns map[string]model.Campaign `json:"campaigns"`
}

func (r *Registry) Save() error {
	if r.journal == nil {
		return fmt.Errorf("campaign registry has no journal")
	}
	state := recoveredState{Campaigns: map[string]model.Campaign{}}
	for id, campaign := range r.Snapshot() {
		state.Campaigns[id.String()] = campaign.Clone()
	}
	_, err := r.journal.SaveSnapshot(state, r.now())
	return err
}

func (r *Registry) RestoreSnapshot(campaigns map[uuid.UUID]model.Campaign) error {
	restored := make(map[uuid.UUID]model.Campaign, len(campaigns))
	for id, campaign := range campaigns {
		if id != campaign.ID {
			return fmt.Errorf("campaign snapshot key does not match identity")
		}
		if err := campaign.Validate(); err != nil {
			return err
		}
		restored[id] = campaign.Clone()
	}
	r.mu.Lock()
	r.campaigns = restored
	r.mu.Unlock()
	return nil
}

func (r *Registry) Recover() error {
	if r.journal == nil {
		return fmt.Errorf("campaign registry has no journal")
	}
	if !r.journal.HasSnapshot() {
		return r.replayEvents()
	}
	var state recoveredState
	snapshot, err := r.journal.LoadSnapshot(&state)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.campaigns = mapFromRecovered(state)
	r.mu.Unlock()
	groups, err := r.journal.Replay()
	if err != nil {
		return err
	}
	for _, group := range groups {
		for _, event := range group.Events {
			if event.Sequence <= snapshot.LastEvent {
				continue
			}
			if err := r.applyEvent(event); err != nil {
				return err
			}
		}
	}
	return nil
}

func mapFromRecovered(state recoveredState) map[uuid.UUID]model.Campaign {
	result := make(map[uuid.UUID]model.Campaign, len(state.Campaigns))
	for _, campaign := range state.Campaigns {
		result[campaign.ID] = campaign.Clone()
	}
	return result
}

func (r *Registry) replayEvents() error {
	groups, err := r.journal.Replay()
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.campaigns = map[uuid.UUID]model.Campaign{}
	r.mu.Unlock()
	for _, group := range groups {
		for _, event := range group.Events {
			if err := r.applyEvent(event); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Registry) applyEvent(event journal.Event) error {
	switch event.Kind {
	case "campaign.created", "campaign.aborted":
		var campaign model.Campaign
		if err := event.Decode(&campaign); err != nil {
			return err
		}
		r.mu.Lock()
		r.campaigns[campaign.ID] = campaign.Clone()
		r.mu.Unlock()
	case "campaign.stage_changed":
		var payload struct {
			To model.Stage `json:"to"`
		}
		if err := event.Decode(&payload); err != nil {
			return err
		}
		r.mu.Lock()
		campaign, ok := r.campaigns[event.CampaignID]
		if ok {
			campaign.Stage = payload.To
			campaign.UpdatedAt = event.OccurredAt
			r.campaigns[event.CampaignID] = campaign
		}
		r.mu.Unlock()
	case "campaign.attribute_changed":
		var payload map[string]string
		if err := event.Decode(&payload); err != nil {
			return err
		}
		r.mu.Lock()
		campaign, ok := r.campaigns[event.CampaignID]
		if ok {
			campaign = campaign.Clone()
			campaign.Attributes[payload["key"]] = payload["value"]
			campaign.UpdatedAt = event.OccurredAt
			r.campaigns[event.CampaignID] = campaign
		}
		r.mu.Unlock()
	}
	return nil
}
