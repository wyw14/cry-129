package sensor

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

type RevisionNotice struct {
	SampleID          uuid.UUID `json:"sample_id"`
	CampaignID        uuid.UUID `json:"campaign_id"`
	IntervalID        uuid.UUID `json:"interval_id"`
	PriorRevisionID   uuid.UUID `json:"prior_revision_id"`
	CurrentRevisionID uuid.UUID `json:"current_revision_id"`
	Revision          uint64    `json:"revision"`
}

func (r *Receiver) CorrectSample(sampleID uuid.UUID, measurements []model.Measurement) (Sample, RevisionNotice, error) {
	current, ok := r.store.Get(sampleID)
	if !ok {
		return Sample{}, RevisionNotice{}, fmt.Errorf("sample %s does not exist", sampleID)
	}
	corrected, err := current.Correct(measurements, r.now())
	if err != nil {
		return Sample{}, RevisionNotice{}, err
	}
	if err := r.store.Put(corrected); err != nil {
		return Sample{}, RevisionNotice{}, err
	}
	notice := RevisionNotice{
		SampleID:          corrected.ID,
		CampaignID:        corrected.CampaignID,
		IntervalID:        corrected.IntervalID,
		PriorRevisionID:   current.RevisionID,
		CurrentRevisionID: corrected.RevisionID,
		Revision:          corrected.Revision,
	}
	return corrected, notice, nil
}

func MeasurementsBySource(measurements []model.Measurement) map[uuid.UUID][]model.Measurement {
	result := map[uuid.UUID][]model.Measurement{}
	for _, measurement := range measurements {
		result[measurement.SourceID] = append(result[measurement.SourceID], measurement)
	}
	return result
}

func LatestByKind(measurements []model.Measurement) map[model.MeasurementKind]model.Measurement {
	result := map[model.MeasurementKind]model.Measurement{}
	for _, measurement := range measurements {
		current, exists := result[measurement.Kind]
		if !exists || measurement.ObservedAt.After(current.ObservedAt) {
			result[measurement.Kind] = measurement
		}
	}
	return result
}
