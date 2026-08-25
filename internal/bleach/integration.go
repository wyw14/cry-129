package bleach

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/quality"
)

func (c *Coordinator) AllowFlow(campaignID uuid.UUID, release quality.Release) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	run, ok := c.runs[campaignID]
	if !ok {
		return fmt.Errorf("bleach run does not exist")
	}
	if !release.ActiveFor(campaignID, run.IntervalID, release.RevisionID) {
		return fmt.Errorf("quality release is not active for bleach run")
	}
	if release.State != quality.DecisionReleased {
		return fmt.Errorf("quality release is not approved")
	}
	return nil
}

func (c *Coordinator) Run(campaignID uuid.UUID) (Run, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	run, ok := c.runs[campaignID]
	return run.Clone(), ok
}

func (c *Coordinator) Recipes() []Recipe {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := make([]Recipe, 0, len(c.recipes))
	for _, recipe := range c.recipes {
		result = append(result, recipe)
	}
	return result
}

func (c *Coordinator) Recipe(revisionID uuid.UUID) (Recipe, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	recipe, ok := c.recipes[revisionID]
	return recipe, ok
}
