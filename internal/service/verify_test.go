package service

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/bleach"
	"pulpflow/internal/model"
)

func TestRecoveryLoadsRecipeGenerationBeforeBleachDosing(t *testing.T) {
	runtime, err := New(Config{DataDirectory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := runtime.Store.Close(); err != nil {
			t.Error(err)
		}
	})
	oldRecipe, err := runtime.Bleach.ApproveRecipe("old", []bleach.Stage{{Name: "old-stage", Chemical: "A", Dose: 1, ResidualMin: .2, ResidualMax: .8, RequiredDwell: time.Minute, MaxSampleGap: time.Minute}})
	if err != nil {
		t.Fatal(err)
	}
	newRecipe := bleach.Recipe{ID: uuid.New(), RevisionID: uuid.New(), Name: "new", Stages: []bleach.Stage{{Name: "new-stage", Chemical: "B", Dose: 2, ResidualMin: .2, ResidualMax: .8, RequiredDwell: time.Minute, MaxSampleGap: time.Minute}}, ApprovedAt: time.Now()}
	campaign := model.Campaign{ID: uuid.New(), RecipeRevision: newRecipe.RevisionID, Interval: model.Interval{ID: uuid.New(), Line: "L1"}}
	if _, ok := runtime.Bleach.Recipe(oldRecipe.RevisionID); !ok {
		t.Fatal("old recipe was not installed")
	}
	run, err := runtime.RecoverBleach(BleachRecovery{Campaign: campaign, Recipe: newRecipe, DoseNow: true})
	if err != nil {
		t.Fatal(err)
	}
	if run.RecipeRevision != newRecipe.RevisionID || run.Dosed["B"] != 2 {
		t.Fatalf("recovered run = %#v", run)
	}
}
