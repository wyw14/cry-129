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
	for _, step := range sequence.Steps {
		if board != nil {
			proof, ok := board.Proof(step.Device)
			if ok && proof.State == interlock.DeviceFailed {
				result.Failure = fmt.Sprintf("interlock %s failed: %s", step.Device, proof.Detail)
				return result
			}
		}
	}
	if len(sequence.Steps) > 0 && sequence.Steps[len(sequence.Steps)-1].State == StepSucceeded {
		result.Complete = true
		return result
	}
	result.Failure = sequenceFailure(sequence)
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
