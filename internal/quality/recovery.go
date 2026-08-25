package quality

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/sensor"
)

type RecoveryState struct {
	Releases []Release `json:"releases"`
}

func (c *Coordinator) HandleRevision(notice sensor.RevisionNotice) (Release, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id, ok := c.byCampaign[notice.CampaignID]
	if !ok {
		return Release{}, fmt.Errorf("campaign %s has no quality decision", notice.CampaignID)
	}
	release := c.releases[id]
	if release.SampleID != notice.SampleID || release.RevisionID != notice.PriorRevisionID {
		return Release{}, fmt.Errorf("quality release does not reference revised sample generation")
	}
	release = release.Revoke("sample revision superseded the accepted evidence", c.now())
	c.releases[id] = release
	return release, nil
}

func (c *Coordinator) Snapshot() RecoveryState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state := RecoveryState{Releases: make([]Release, 0, len(c.releases))}
	for _, release := range c.releases {
		state.Releases = append(state.Releases, release)
	}
	return state
}

func (c *Coordinator) Restore(state RecoveryState) error {
	releases := make(map[uuid.UUID]Release, len(state.Releases))
	byCampaign := make(map[uuid.UUID]uuid.UUID, len(state.Releases))
	for _, release := range state.Releases {
		if release.ID == uuid.Nil || release.CampaignID == uuid.Nil {
			return fmt.Errorf("quality recovery state is invalid")
		}
		if existing, ok := byCampaign[release.CampaignID]; ok && existing != release.ID {
			return fmt.Errorf("campaign %s has multiple current releases", release.CampaignID)
		}
		releases[release.ID] = release
		byCampaign[release.CampaignID] = release.ID
	}
	c.mu.Lock()
	c.releases = releases
	c.byCampaign = byCampaign
	c.mu.Unlock()
	return nil
}
