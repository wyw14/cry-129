package journal

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestStorePersistsEventsAndSnapshot(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	event, err := NewEvent("campaign.created", uuid.New(), uuid.New(), map[string]string{"stage": "charging"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	written, err := store.Append(event)
	if err != nil {
		t.Fatal(err)
	}
	if written.Sequence != 1 {
		t.Fatalf("sequence = %d", written.Sequence)
	}
	if _, err := store.SaveSnapshot(map[string]int{"campaigns": 1}, time.Now()); err != nil {
		t.Fatal(err)
	}
	var state map[string]int
	if _, err := store.LoadSnapshot(&state); err != nil {
		t.Fatal(err)
	}
	if state["campaigns"] != 1 {
		t.Fatalf("snapshot = %#v", state)
	}
}

func TestStoreFailureDoesNotAdvanceSequence(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	event, err := NewEvent("profile.completed", uuid.New(), uuid.New(), map[string]bool{"complete": true}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(event); err == nil {
		t.Fatal("expected append failure")
	}
	if store.LastSequence() != 0 {
		t.Fatalf("sequence advanced to %d", store.LastSequence())
	}
}
