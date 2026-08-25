package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/bleach"
	"pulpflow/internal/model"
	"pulpflow/internal/washer"
)

type BleachRecovery struct {
	Campaign model.Campaign `json:"campaign"`
	Recipe   bleach.Recipe  `json:"recipe"`
	DoseNow  bool           `json:"dose_now"`
}

func (r *Runtime) RecoverBleach(input BleachRecovery) (bleach.Run, error) {
	known := r.Bleach.Recipes()
	if len(known) > 0 {
		stale := input.Campaign
		stale.RecipeRevision = known[0].RevisionID
		run, err := r.Bleach.Start(stale)
		if err != nil {
			return bleach.Run{}, err
		}
		if input.DoseNow {
			run, err = r.Bleach.Dose(stale.ID)
			if err != nil {
				return bleach.Run{}, err
			}
		}
		if err := r.Bleach.RestoreRecipe(input.Recipe); err != nil {
			return bleach.Run{}, err
		}
		return run, nil
	}
	if err := r.Bleach.RestoreRecipe(input.Recipe); err != nil {
		return bleach.Run{}, err
	}
	run, err := r.Bleach.Start(input.Campaign)
	if err != nil {
		return bleach.Run{}, err
	}
	if input.DoseNow {
		return r.Bleach.Dose(input.Campaign.ID)
	}
	return run, nil
}

type CreateCampaignRequest struct {
	Line           string    `json:"line"`
	StartChip      int64     `json:"start_chip"`
	EndChip        int64     `json:"end_chip"`
	RecipeRevision uuid.UUID `json:"recipe_revision"`
}

func (r *Runtime) CreateCampaign(request CreateCampaignRequest) (model.Campaign, model.Operation, error) {
	if request.RecipeRevision == uuid.Nil {
		return model.Campaign{}, model.Operation{}, fmt.Errorf("recipe revision is required")
	}
	intervalCampaign, err := r.Campaigns.Create(request.Line, request.StartChip, request.EndChip, request.RecipeRevision)
	if err != nil {
		return model.Campaign{}, model.Operation{}, err
	}
	operation, err := model.NewOperation("campaign.create", intervalCampaign.ID, r.now())
	if err != nil {
		return model.Campaign{}, model.Operation{}, err
	}
	operation, err = operation.Start()
	if err != nil {
		return model.Campaign{}, model.Operation{}, err
	}
	if err := r.Commission(intervalCampaign); err != nil {
		failed, finishErr := operation.Finish(err, r.now())
		if finishErr == nil {
			r.Book.PutOperation(failed)
		}
		return model.Campaign{}, failed, err
	}
	intervalCampaign, _ = r.Campaigns.Get(intervalCampaign.ID)
	operation, err = operation.Finish(nil, r.now())
	if err != nil {
		return model.Campaign{}, model.Operation{}, err
	}
	r.Book.PutOperation(operation)
	return intervalCampaign, operation, nil
}

func (r *Runtime) AdvanceCampaign(id uuid.UUID, next model.Stage) (model.Campaign, model.Operation, error) {
	campaignValue, ok := r.Campaigns.Get(id)
	if !ok {
		return model.Campaign{}, model.Operation{}, fmt.Errorf("campaign %s does not exist", id)
	}
	operation, err := model.NewOperation("campaign.advance", id, r.now())
	if err != nil {
		return model.Campaign{}, model.Operation{}, err
	}
	operation, err = operation.Start()
	if err != nil {
		return model.Campaign{}, model.Operation{}, err
	}
	advanced, advanceErr := r.Campaigns.Advance(id, next, map[string]any{"previous": campaignValue.Stage})
	operation, finishErr := operation.Finish(advanceErr, r.now())
	if finishErr != nil {
		return model.Campaign{}, model.Operation{}, finishErr
	}
	r.Book.PutOperation(operation)
	if advanceErr != nil {
		r.RecordIncident(id, "campaign", "warning", advanceErr.Error())
		return model.Campaign{}, operation, advanceErr
	}
	return advanced, operation, nil
}

func (r *Runtime) StartWash(ctx context.Context, id uuid.UUID) (washer.Sequence, error) {
	campaignValue, ok := r.Campaigns.Get(id)
	if !ok {
		return washer.Sequence{}, fmt.Errorf("campaign %s does not exist", id)
	}
	steps := []washer.Step{
		{Name: "seal-displacement-valve", Device: "WV-DISPLACE", Target: "closed"},
		{Name: "start-filtrate-pump", Device: "WP-FILTRATE", Target: "running"},
		{Name: "open-shower-bank-a", Device: "WS-A", Target: "open"},
		{Name: "open-shower-bank-b", Device: "WS-B", Target: "open"},
	}
	return r.Washer.Start(ctx, campaignValue, steps)
}

func (r *Runtime) AbortCampaign(id uuid.UUID, reason string) (model.Campaign, error) {
	if _, exists := r.Washer.State(id); exists {
		if err := r.Washer.Abort(id); err != nil {
			return model.Campaign{}, err
		}
	}
	aborted, err := r.Campaigns.Abort(id, reason)
	if err != nil {
		return model.Campaign{}, err
	}
	r.RecordIncident(id, "campaign", "critical", reason)
	return aborted, nil
}

func (r *Runtime) RecordIncident(campaignID uuid.UUID, component, severity, message string) model.Incident {
	incident := model.NewIncident(campaignID, component, severity, message, r.now())
	r.Book.PutIncident(incident)
	return incident
}

func (r *Runtime) recordExpiredLeases() {
	for _, tank := range r.Blow.Tanks() {
		if tank.Owner == uuid.Nil {
			continue
		}
		if _, active := r.Arbiter.Current(tank.Name); !active {
			r.RecordIncident(tank.Owner, "blow", "warning", fmt.Sprintf("lease expired for %s", tank.Name))
		}
	}
}
