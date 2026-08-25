package quality

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
	"pulpflow/internal/sensor"
)

type Coordinator struct {
	mu         sync.RWMutex
	releases   map[uuid.UUID]Release
	byCampaign map[uuid.UUID]uuid.UUID
	now        func() time.Time
}

func NewCoordinator(now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{releases: map[uuid.UUID]Release{}, byCampaign: map[uuid.UUID]uuid.UUID{}, now: now}
}

func (c *Coordinator) Evaluate(campaign model.Campaign, sample sensor.Sample) (Release, error) {
	if sample.CampaignID != campaign.ID || sample.IntervalID != campaign.Interval.ID {
		return Release{}, fmt.Errorf("sample does not belong to campaign interval")
	}
	votes := make([]Vote, 0, len(sample.Measurements))
	seenSources := map[uuid.UUID]bool{}
	for _, measurement := range sample.Measurements {
		accepted := measurement.Independent && measurement.Value >= 0
		if seenSources[measurement.SourceID] {
			accepted = false
		}
		if accepted {
			seenSources[measurement.SourceID] = true
		}
		votes = append(votes, Vote{
			MeasurementID: measurement.ID,
			SourceID:      measurement.SourceID,
			Kind:          string(measurement.Kind),
			Accepted:      accepted,
			Reason:        voteReason(accepted, measurement.Independent),
		})
	}
	release, err := NewRelease(campaign.ID, campaign.Interval.ID, sample.ID, sample.RevisionID, votes, c.now())
	if err != nil {
		return Release{}, err
	}
	c.mu.Lock()
	c.releases[release.ID] = release
	c.byCampaign[campaign.ID] = release.ID
	c.mu.Unlock()
	return release, nil
}

func voteReason(accepted, independent bool) string {
	if accepted {
		return "independent measurement accepted"
	}
	if !independent {
		return "derived measurement shares its physical source"
	}
	return "measurement source is already represented"
}

func (c *Coordinator) Current(campaignID uuid.UUID) (Release, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	id, ok := c.byCampaign[campaignID]
	if !ok {
		return Release{}, false
	}
	release, ok := c.releases[id]
	release.Votes = append([]Vote(nil), release.Votes...)
	return release, ok
}

func (c *Coordinator) AcceptLabResult(campaign model.Campaign, sample sensor.Sample) (Release, error) {
	sample.CampaignID = campaign.ID
	sample.IntervalID = campaign.Interval.ID
	for index := range sample.Measurements {
		sample.Measurements[index].CampaignID = campaign.ID
		sample.Measurements[index].IntervalID = campaign.Interval.ID
	}
	return c.Evaluate(campaign, sample)
}
