package washer

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
)

type StageResult struct {
	CampaignID uuid.UUID `json:"campaign_id"`
	Complete   bool      `json:"complete"`
	Failure    string    `json:"failure,omitempty"`
	Steps      []Step    `json:"steps"`
}

func Aggregate(sequence Sequence, board *interlock.Board) StageResult {
	result := StageResult{CampaignID: sequence.CampaignID, Steps: append([]Step(nil), sequence.Steps...)}
	if sequence.State != StepSucceeded {
		result.Failure = sequenceFailure(sequence)
		return result
	}
	for _, step := range sequence.Steps {
		if step.State != StepSucceeded {
			result.Failure = fmt.Sprintf("wash step %s is %s", step.Name, step.State)
			return result
		}
		if board != nil {
			proof, ok := board.Proof(step.Device)
			if ok && proof.State == interlock.DeviceFailed {
				result.Failure = fmt.Sprintf("interlock %s failed: %s", step.Device, proof.Detail)
				return result
			}
		}
	}
	result.Complete = true
	return result
}

func sequenceFailure(sequence Sequence) string {
	for _, step := range sequence.Steps {
		if step.Error != "" {
			return step.Error
		}
	}
	return fmt.Sprintf("wash sequence is %s", sequence.State)
}
