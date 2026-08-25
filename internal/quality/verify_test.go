package quality

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
	"pulpflow/internal/sensor"
)

func TestQualityQuorumRequiresIndependentMeasurements(t *testing.T) {
	coordinator := NewCoordinator(time.Now)
	campaign := model.Campaign{ID: uuid.New(), Interval: model.Interval{ID: uuid.New(), Line: "L1"}, RecipeRevision: uuid.New()}
	source := model.Measurement{ID: uuid.New(), CampaignID: campaign.ID, IntervalID: campaign.Interval.ID, SourceID: uuid.New(), Kind: model.MeasurementSpectrum, Independent: true, Value: 1}
	derived := model.DerivedMeasurement(source, model.MeasurementKappa, 1, "kappa")
	sample := sensor.Sample{ID: uuid.New(), CampaignID: campaign.ID, IntervalID: campaign.Interval.ID, Revision: 1, RevisionID: uuid.New(), Measurements: []model.Measurement{source, derived}}
	release, err := coordinator.Evaluate(campaign, sample)
	if err != nil {
		t.Fatal(err)
	}
	if release.State != DecisionPending {
		t.Fatalf("release state = %s", release.State)
	}
}
