package liquor

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
	"pulpflow/internal/model"
	"pulpflow/internal/quality"
)

func TestLiquorDiversionIsolatesFiberPathBeforeRecovery(t *testing.T) {
	board := interlock.NewBoard()
	coordinator := NewCoordinator(board, nil, time.Now)
	campaign := model.Campaign{ID: uuid.New(), Interval: model.Interval{ID: uuid.New(), Line: "L1"}}
	if _, err := coordinator.Prepare(campaign, "FIBER-VALVE", "RECOVERY-VALVE"); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.Request(campaign.ID, DirectionRecovery); err != nil {
		t.Fatal(err)
	}
	release := quality.Release{CampaignID: campaign.ID, IntervalID: campaign.Interval.ID, RevisionID: uuid.New(), State: quality.DecisionReleased}
	if _, err := coordinator.Connect(campaign.ID, release); err == nil {
		t.Fatal("recovery route opened before fiber isolation")
	}
}
