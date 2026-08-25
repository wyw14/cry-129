package quality

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
	"pulpflow/internal/sensor"
)

func TestCorrectedSampleRevisionRevokesQualityRelease(t *testing.T) {
	coordinator := NewCoordinator(time.Now)
	store := sensor.NewStore()
	campaign := model.Campaign{ID: uuid.New(), Interval: model.Interval{ID: uuid.New(), Line: "L1"}, RecipeRevision: uuid.New()}
	sample := sensor.Sample{ID: uuid.New(), CampaignID: campaign.ID, IntervalID: campaign.Interval.ID, Revision: 1, RevisionID: uuid.New(), Measurements: []model.Measurement{{ID: uuid.New(), CampaignID: campaign.ID, IntervalID: campaign.Interval.ID, SourceID: uuid.New(), Independent: true, Value: 1}, {ID: uuid.New(), CampaignID: campaign.ID, IntervalID: campaign.Interval.ID, SourceID: uuid.New(), Independent: true, Value: 1}}}
	if err := store.Put(sample); err != nil {
		t.Fatal(err)
	}
	release, err := coordinator.Evaluate(campaign, sample)
	if err != nil || release.State != DecisionReleased {
		t.Fatalf("release = %#v, err = %v", release, err)
	}
	corrected := sample
	corrected.Revision = 2
	corrected.RevisionID = uuid.New()
	if _, err := coordinator.HandleRevision(sensor.RevisionNotice{SampleID: sample.ID, CampaignID: campaign.ID, PriorRevisionID: sample.RevisionID, CurrentRevisionID: corrected.RevisionID, Revision: corrected.Revision}); err != nil {
		t.Fatal(err)
	}
	current, _ := coordinator.Current(campaign.ID)
	if current.State != DecisionRevoked {
		t.Fatalf("release state = %s", current.State)
	}
}
