package quality

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type DecisionState string

const (
	DecisionPending  DecisionState = "pending"
	DecisionReleased DecisionState = "released"
	DecisionRejected DecisionState = "rejected"
	DecisionRevoked  DecisionState = "revoked"
)

type Vote struct {
	MeasurementID uuid.UUID `json:"measurement_id"`
	SourceID      uuid.UUID `json:"source_id"`
	Kind          string    `json:"kind"`
	Accepted      bool      `json:"accepted"`
	Reason        string    `json:"reason"`
}

type Release struct {
	ID         uuid.UUID     `json:"id"`
	CampaignID uuid.UUID     `json:"campaign_id"`
	IntervalID uuid.UUID     `json:"interval_id"`
	SampleID   uuid.UUID     `json:"sample_id"`
	RevisionID uuid.UUID     `json:"revision_id"`
	State      DecisionState `json:"state"`
	Votes      []Vote        `json:"votes"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
	Reason     string        `json:"reason,omitempty"`
}

func NewRelease(campaignID, intervalID, sampleID, revisionID uuid.UUID, votes []Vote, now time.Time) (Release, error) {
	if campaignID == uuid.Nil || intervalID == uuid.Nil || sampleID == uuid.Nil || revisionID == uuid.Nil {
		return Release{}, fmt.Errorf("quality release identities are required")
	}
	acceptedSources := map[uuid.UUID]bool{}
	for _, vote := range votes {
		if vote.Accepted {
			acceptedSources[vote.SourceID] = true
		}
	}
	state := DecisionPending
	if len(acceptedSources) >= 2 {
		state = DecisionReleased
	} else if len(votes) > 0 && len(acceptedSources) == 0 {
		state = DecisionRejected
	}
	return Release{
		ID:         uuid.New(),
		CampaignID: campaignID,
		IntervalID: intervalID,
		SampleID:   sampleID,
		RevisionID: revisionID,
		State:      state,
		Votes:      append([]Vote(nil), votes...),
		CreatedAt:  now.UTC(),
		UpdatedAt:  now.UTC(),
	}, nil
}

func (r Release) Revoke(reason string, now time.Time) Release {
	copy := r
	copy.State = DecisionRevoked
	copy.Reason = reason
	copy.UpdatedAt = now.UTC()
	return copy
}

func (r Release) ActiveFor(campaignID, intervalID, revisionID uuid.UUID) bool {
	return r.State == DecisionReleased && r.CampaignID == campaignID && r.IntervalID == intervalID && r.RevisionID == revisionID
}
