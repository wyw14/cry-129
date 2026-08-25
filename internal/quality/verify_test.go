package quality

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
	"pulpflow/internal/sensor"
)

func TestLateLabResultCannotReleaseNextPulpInterval(t *testing.T) {
	coordinator := NewCoordinator(time.Now)
	first := model.Campaign{ID: uuid.New(), Interval: model.Interval{ID: uuid.New(), Line: "L1"}, RecipeRevision: uuid.New()}
	next := model.Campaign{ID: uuid.New(), Interval: model.Interval{ID: uuid.New(), Line: "L1"}, RecipeRevision: uuid.New()}
	sample := sensor.Sample{ID: uuid.New(), CampaignID: first.ID, IntervalID: first.Interval.ID, Revision: 1, RevisionID: uuid.New(), Measurements: []model.Measurement{{ID: uuid.New(), CampaignID: first.ID, IntervalID: first.Interval.ID, SourceID: uuid.New(), Independent: true, Value: 1}}}
	if _, err := coordinator.AcceptLabResult(next, sample); err == nil {
		t.Fatal("late result was accepted for next interval")
	}
}
