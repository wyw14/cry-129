package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Campaign struct {
	ID             uuid.UUID         `json:"id"`
	OperationID    uuid.UUID         `json:"operation_id"`
	Line           string            `json:"line"`
	RecipeRevision uuid.UUID         `json:"recipe_revision"`
	Interval       Interval          `json:"interval"`
	Stage          Stage             `json:"stage"`
	Epoch          uint64            `json:"epoch"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	Attributes     map[string]string `json:"attributes"`
	Failure        string            `json:"failure,omitempty"`
}

func NewCampaign(line string, interval Interval, recipeRevision uuid.UUID, now time.Time) (Campaign, error) {
	if line == "" || interval.Line != line {
		return Campaign{}, fmt.Errorf("campaign line and interval line must match")
	}
	if recipeRevision == uuid.Nil {
		return Campaign{}, fmt.Errorf("recipe revision is required")
	}
	return Campaign{
		ID:             uuid.New(),
		OperationID:    uuid.New(),
		Line:           line,
		RecipeRevision: recipeRevision,
		Interval:       interval,
		Stage:          StageCharging,
		Epoch:          1,
		CreatedAt:      now.UTC(),
		UpdatedAt:      now.UTC(),
		Attributes:     map[string]string{},
	}, nil
}

func (c Campaign) Clone() Campaign {
	copy := c
	copy.Attributes = make(map[string]string, len(c.Attributes))
	for key, value := range c.Attributes {
		copy.Attributes[key] = value
	}
	return copy
}

func (c Campaign) Validate() error {
	if c.ID == uuid.Nil || c.OperationID == uuid.Nil {
		return fmt.Errorf("campaign identities are required")
	}
	if c.Line == "" || c.Interval.Line != c.Line {
		return fmt.Errorf("campaign line is inconsistent")
	}
	if !c.Stage.Valid() {
		return fmt.Errorf("campaign stage %q is invalid", c.Stage)
	}
	if c.Epoch == 0 {
		return fmt.Errorf("campaign epoch must be positive")
	}
	return nil
}

func (c Campaign) WithStage(next Stage, now time.Time) (Campaign, error) {
	if err := c.Stage.RequireTransition(next); err != nil {
		return Campaign{}, err
	}
	copy := c.Clone()
	copy.Stage = next
	copy.UpdatedAt = now.UTC()
	if next == StageAborted && copy.Failure == "" {
		copy.Failure = "campaign aborted"
	}
	return copy, nil
}

func (c Campaign) WithFailure(reason string, now time.Time) Campaign {
	copy := c.Clone()
	copy.Stage = StageAborted
	copy.Failure = reason
	copy.UpdatedAt = now.UTC()
	return copy
}

func (c Campaign) NextEpoch(now time.Time) Campaign {
	copy := c.Clone()
	copy.Epoch++
	copy.UpdatedAt = now.UTC()
	return copy
}
