package campaign

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/journal"
	"pulpflow/internal/model"
)

func (r *Registry) Advance(id uuid.UUID, next model.Stage, evidence any) (model.Campaign, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.campaigns[id]
	if !ok {
		return model.Campaign{}, fmt.Errorf("campaign %s does not exist", id)
	}
	updated, err := current.WithStage(next, r.now())
	if err != nil {
		return model.Campaign{}, err
	}
	if r.journal != nil {
		payload := map[string]any{
			"from":     current.Stage,
			"to":       next,
			"epoch":    updated.Epoch,
			"evidence": evidence,
		}
		event, eventErr := journal.NewEvent("campaign.stage_changed", id, current.OperationID, payload, r.now())
		if eventErr != nil {
			return model.Campaign{}, eventErr
		}
		if _, appendErr := r.journal.Append(event); appendErr != nil {
			return model.Campaign{}, appendErr
		}
	}
	r.campaigns[id] = updated.Clone()
	return updated.Clone(), nil
}

func (r *Registry) Abort(id uuid.UUID, reason string) (model.Campaign, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.campaigns[id]
	if !ok {
		return model.Campaign{}, fmt.Errorf("campaign %s does not exist", id)
	}
	if current.Stage.Terminal() {
		return model.Campaign{}, fmt.Errorf("campaign %s is already terminal", id)
	}
	updated := current.WithFailure(reason, r.now())
	if r.journal != nil {
		event, eventErr := journal.NewEvent("campaign.aborted", id, current.OperationID, updated, r.now())
		if eventErr != nil {
			return model.Campaign{}, eventErr
		}
		if _, appendErr := r.journal.Append(event); appendErr != nil {
			return model.Campaign{}, appendErr
		}
	}
	r.campaigns[id] = updated.Clone()
	return updated.Clone(), nil
}

func (r *Registry) SetAttribute(id uuid.UUID, key, value string) (model.Campaign, error) {
	if key == "" {
		return model.Campaign{}, fmt.Errorf("attribute key is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.campaigns[id]
	if !ok {
		return model.Campaign{}, fmt.Errorf("campaign %s does not exist", id)
	}
	updated := current.Clone()
	updated.Attributes[key] = value
	updated.UpdatedAt = r.now().UTC()
	if r.journal != nil {
		event, eventErr := journal.NewEvent("campaign.attribute_changed", id, current.OperationID, map[string]string{"key": key, "value": value}, r.now())
		if eventErr != nil {
			return model.Campaign{}, eventErr
		}
		if _, appendErr := r.journal.Append(event); appendErr != nil {
			return model.Campaign{}, appendErr
		}
	}
	r.campaigns[id] = updated.Clone()
	return updated.Clone(), nil
}
