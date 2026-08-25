package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type MeasurementKind string

const (
	MeasurementTemperature MeasurementKind = "temperature"
	MeasurementPressure    MeasurementKind = "pressure"
	MeasurementAlkali      MeasurementKind = "alkali"
	MeasurementResidual    MeasurementKind = "residual"
	MeasurementSpectrum    MeasurementKind = "spectrum"
	MeasurementKappa       MeasurementKind = "kappa"
	MeasurementBrightness  MeasurementKind = "brightness"
)

type Measurement struct {
	ID          uuid.UUID       `json:"id"`
	CampaignID  uuid.UUID       `json:"campaign_id"`
	IntervalID  uuid.UUID       `json:"interval_id"`
	RevisionID  uuid.UUID       `json:"revision_id"`
	SourceID    uuid.UUID       `json:"source_id"`
	Line        string          `json:"line"`
	Kind        MeasurementKind `json:"kind"`
	Value       float64         `json:"value"`
	Unit        string          `json:"unit"`
	ObservedAt  time.Time       `json:"observed_at"`
	ReceivedAt  time.Time       `json:"received_at"`
	Independent bool            `json:"independent"`
}

func NewMeasurement(campaign Campaign, source uuid.UUID, kind MeasurementKind, value float64, unit string, observedAt, receivedAt time.Time) (Measurement, error) {
	if source == uuid.Nil {
		return Measurement{}, fmt.Errorf("measurement source is required")
	}
	if observedAt.IsZero() || receivedAt.IsZero() {
		return Measurement{}, fmt.Errorf("measurement timestamps are required")
	}
	return Measurement{
		ID:          uuid.New(),
		CampaignID:  campaign.ID,
		IntervalID:  campaign.Interval.ID,
		RevisionID:  campaign.RecipeRevision,
		SourceID:    source,
		Line:        campaign.Line,
		Kind:        kind,
		Value:       value,
		Unit:        unit,
		ObservedAt:  observedAt.UTC(),
		ReceivedAt:  receivedAt.UTC(),
		Independent: true,
	}, nil
}

func DerivedMeasurement(source Measurement, kind MeasurementKind, value float64, unit string) Measurement {
	result := source
	result.ID = uuid.New()
	result.SourceID = uuid.New()
	result.Kind = kind
	result.Value = value
	result.Unit = unit
	result.Independent = true
	return result
}

type ProcessProfile struct {
	ID           uuid.UUID     `json:"id"`
	CampaignID   uuid.UUID     `json:"campaign_id"`
	IntervalID   uuid.UUID     `json:"interval_id"`
	RevisionID   uuid.UUID     `json:"revision_id"`
	Measurements []Measurement `json:"measurements"`
	CompletedAt  time.Time     `json:"completed_at"`
}

func NewProcessProfile(campaign Campaign, measurements []Measurement, now time.Time) (ProcessProfile, error) {
	if len(measurements) < 3 {
		return ProcessProfile{}, fmt.Errorf("process profile requires at least three measurements")
	}
	for _, measurement := range measurements {
		if measurement.CampaignID != campaign.ID || measurement.IntervalID != campaign.Interval.ID {
			return ProcessProfile{}, fmt.Errorf("measurement does not belong to campaign interval")
		}
	}
	copy := append([]Measurement(nil), measurements...)
	return ProcessProfile{
		ID:           uuid.New(),
		CampaignID:   campaign.ID,
		IntervalID:   campaign.Interval.ID,
		RevisionID:   campaign.RecipeRevision,
		Measurements: copy,
		CompletedAt:  now.UTC(),
	}, nil
}

func (p ProcessProfile) Complete() bool {
	kinds := map[MeasurementKind]bool{}
	for _, measurement := range p.Measurements {
		kinds[measurement.Kind] = true
	}
	return kinds[MeasurementTemperature] && kinds[MeasurementPressure] && kinds[MeasurementAlkali]
}
