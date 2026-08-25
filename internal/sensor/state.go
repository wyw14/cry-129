package sensor

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

type Sample struct {
	ID           uuid.UUID           `json:"id"`
	CampaignID   uuid.UUID           `json:"campaign_id"`
	IntervalID   uuid.UUID           `json:"interval_id"`
	Revision     uint64              `json:"revision"`
	RevisionID   uuid.UUID           `json:"revision_id"`
	Measurements []model.Measurement `json:"measurements"`
	Status       string              `json:"status"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
}

func NewSample(campaign model.Campaign, measurements []model.Measurement, now time.Time) (Sample, error) {
	if len(measurements) == 0 {
		return Sample{}, fmt.Errorf("sample requires measurements")
	}
	for _, measurement := range measurements {
		if measurement.CampaignID != campaign.ID || measurement.IntervalID != campaign.Interval.ID {
			return Sample{}, fmt.Errorf("measurement does not belong to sample campaign")
		}
	}
	return Sample{
		ID:           uuid.New(),
		CampaignID:   campaign.ID,
		IntervalID:   campaign.Interval.ID,
		Revision:     1,
		RevisionID:   uuid.New(),
		Measurements: append([]model.Measurement(nil), measurements...),
		Status:       "current",
		CreatedAt:    now.UTC(),
		UpdatedAt:    now.UTC(),
	}, nil
}

func (s Sample) Correct(measurements []model.Measurement, now time.Time) (Sample, error) {
	if len(measurements) == 0 {
		return Sample{}, fmt.Errorf("sample correction requires measurements")
	}
	copy := s
	copy.Revision++
	copy.RevisionID = uuid.New()
	copy.Measurements = append([]model.Measurement(nil), measurements...)
	copy.Status = "corrected"
	copy.UpdatedAt = now.UTC()
	return copy, nil
}

type Store struct {
	mu         sync.RWMutex
	samples    map[uuid.UUID]Sample
	byCampaign map[uuid.UUID][]uuid.UUID
}

func NewStore() *Store {
	return &Store{samples: map[uuid.UUID]Sample{}, byCampaign: map[uuid.UUID][]uuid.UUID{}}
}

func (s *Store) Put(sample Sample) error {
	if sample.ID == uuid.Nil || sample.CampaignID == uuid.Nil || sample.Revision == 0 {
		return fmt.Errorf("sample identity is invalid")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.samples[sample.ID]
	if exists && sample.Revision <= current.Revision {
		return fmt.Errorf("sample revision must increase")
	}
	if !exists {
		s.byCampaign[sample.CampaignID] = append(s.byCampaign[sample.CampaignID], sample.ID)
	}
	s.samples[sample.ID] = sample
	return nil
}

func (s *Store) Get(id uuid.UUID) (Sample, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sample, ok := s.samples[id]
	sample.Measurements = append([]model.Measurement(nil), sample.Measurements...)
	return sample, ok
}

func (s *Store) CampaignSamples(campaignID uuid.UUID) []Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.byCampaign[campaignID]
	result := make([]Sample, 0, len(ids))
	for _, id := range ids {
		result = append(result, s.samples[id])
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].UpdatedAt.Before(result[j].UpdatedAt)
	})
	return result
}
