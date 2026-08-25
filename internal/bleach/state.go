package bleach

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

type Recipe struct {
	ID         uuid.UUID `json:"id"`
	RevisionID uuid.UUID `json:"revision_id"`
	Name       string    `json:"name"`
	Stages     []Stage   `json:"stages"`
	ApprovedAt time.Time `json:"approved_at"`
}

type Stage struct {
	Name          string        `json:"name"`
	Chemical      string        `json:"chemical"`
	Dose          float64       `json:"dose"`
	ResidualMin   float64       `json:"residual_min"`
	ResidualMax   float64       `json:"residual_max"`
	RequiredDwell time.Duration `json:"required_dwell"`
	MaxSampleGap  time.Duration `json:"max_sample_gap"`
}

func NewRecipe(name string, stages []Stage, now time.Time) (Recipe, error) {
	if name == "" || len(stages) == 0 {
		return Recipe{}, fmt.Errorf("bleach recipe requires a name and stages")
	}
	for _, stage := range stages {
		if stage.Name == "" || stage.Chemical == "" || stage.Dose <= 0 || stage.ResidualMax <= stage.ResidualMin || stage.RequiredDwell <= 0 || stage.MaxSampleGap <= 0 {
			return Recipe{}, fmt.Errorf("bleach recipe stage is invalid")
		}
	}
	return Recipe{ID: uuid.New(), RevisionID: uuid.New(), Name: name, Stages: append([]Stage(nil), stages...), ApprovedAt: now.UTC()}, nil
}

type Run struct {
	ID             uuid.UUID           `json:"id"`
	CampaignID     uuid.UUID           `json:"campaign_id"`
	IntervalID     uuid.UUID           `json:"interval_id"`
	RecipeID       uuid.UUID           `json:"recipe_id"`
	RecipeRevision uuid.UUID           `json:"recipe_revision"`
	StageIndex     int                 `json:"stage_index"`
	Measurements   []model.Measurement `json:"measurements"`
	Dosed          map[string]float64  `json:"dosed"`
	Completed      bool                `json:"completed"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

func NewRun(campaign model.Campaign, recipe Recipe, now time.Time) (Run, error) {
	if campaign.RecipeRevision != recipe.RevisionID {
		return Run{}, fmt.Errorf("campaign recipe revision does not match bleach recipe")
	}
	return Run{
		ID:             uuid.New(),
		CampaignID:     campaign.ID,
		IntervalID:     campaign.Interval.ID,
		RecipeID:       recipe.ID,
		RecipeRevision: recipe.RevisionID,
		Dosed:          map[string]float64{},
		UpdatedAt:      now.UTC(),
	}, nil
}

func (r Run) Clone() Run {
	r.Measurements = append([]model.Measurement(nil), r.Measurements...)
	copyDosed := make(map[string]float64, len(r.Dosed))
	for key, value := range r.Dosed {
		copyDosed[key] = value
	}
	r.Dosed = copyDosed
	return r
}
