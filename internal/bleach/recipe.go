package bleach

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/model"
	"pulpflow/internal/quality"
)

func (c *Coordinator) ApproveRecipe(name string, stages []Stage) (Recipe, error) {
	recipe, err := NewRecipe(name, stages, c.now())
	if err != nil {
		return Recipe{}, err
	}
	c.mu.Lock()
	c.recipes[recipe.RevisionID] = recipe
	c.mu.Unlock()
	return recipe, nil
}

func (c *Coordinator) RestoreRecipe(recipe Recipe) error {
	if recipe.ID == uuid.Nil || recipe.RevisionID == uuid.Nil || recipe.Name == "" || len(recipe.Stages) == 0 {
		return fmt.Errorf("restored bleach recipe is invalid")
	}
	c.mu.Lock()
	c.recipes[recipe.RevisionID] = recipe
	c.mu.Unlock()
	return nil
}

func (c *Coordinator) Start(campaign model.Campaign) (Run, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	recipe, ok := c.recipes[campaign.RecipeRevision]
	if !ok {
		return Run{}, fmt.Errorf("bleach recipe revision %s is not loaded", campaign.RecipeRevision)
	}
	run, err := NewRun(campaign, recipe, c.now())
	if err != nil {
		return Run{}, err
	}
	c.runs[campaign.ID] = run
	return run.Clone(), nil
}

func (c *Coordinator) Dose(campaignID uuid.UUID) (Run, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	run, ok := c.runs[campaignID]
	if !ok {
		return Run{}, fmt.Errorf("bleach run does not exist")
	}
	recipe := c.recipes[run.RecipeRevision]
	if run.StageIndex >= len(recipe.Stages) {
		return Run{}, fmt.Errorf("bleach run has no current stage")
	}
	stage := recipe.Stages[run.StageIndex]
	run = run.Clone()
	run.Dosed[stage.Chemical] += stage.Dose
	run.UpdatedAt = c.now().UTC()
	c.runs[campaignID] = run
	return run.Clone(), nil
}

func (c *Coordinator) Observe(campaignID uuid.UUID, measurement model.Measurement) (Run, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	run, ok := c.runs[campaignID]
	if !ok || measurement.CampaignID != campaignID || measurement.IntervalID != run.IntervalID {
		return Run{}, fmt.Errorf("measurement does not belong to bleach run")
	}
	run = run.Clone()
	run.Measurements = append(run.Measurements, measurement)
	run.UpdatedAt = c.now().UTC()
	c.runs[campaignID] = run
	return run.Clone(), nil
}

func (c *Coordinator) CompleteStage(campaignID uuid.UUID) (Run, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	run, ok := c.runs[campaignID]
	if !ok {
		return Run{}, fmt.Errorf("bleach run does not exist")
	}
	recipe := c.recipes[run.RecipeRevision]
	if run.StageIndex >= len(recipe.Stages) {
		return Run{}, fmt.Errorf("bleach stage index is out of range")
	}
	stage := recipe.Stages[run.StageIndex]
	if _, err := quality.EvaluateWindow(model.MeasurementResidual, run.Measurements, stage.ResidualMin, stage.ResidualMax, stage.RequiredDwell, stage.MaxSampleGap); err != nil {
		return Run{}, err
	}
	run = run.Clone()
	run.StageIndex++
	run.Completed = run.StageIndex == len(recipe.Stages)
	run.Measurements = nil
	run.UpdatedAt = c.now().UTC()
	c.runs[campaignID] = run
	return run.Clone(), nil
}
