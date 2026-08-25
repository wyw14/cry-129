package service

import (
	"fmt"

	"github.com/google/uuid"

	"pulpflow/internal/chipfeed"
	"pulpflow/internal/digester"
	"pulpflow/internal/interlock"
	"pulpflow/internal/liquor"
	"pulpflow/internal/model"
	"pulpflow/internal/quality"
)

type RuntimeState struct {
	Campaigns  map[uuid.UUID]model.Campaign `json:"campaigns"`
	Interlocks interlock.State              `json:"interlocks"`
	ChipFeed   chipfeed.RecoveryState       `json:"chip_feed"`
	Digesters  digester.RecoveryState       `json:"digesters"`
	Quality    quality.RecoveryState        `json:"quality"`
	Liquor     liquor.RecoveryState         `json:"liquor"`
	Book       BookState                    `json:"book"`
}

func (r *Runtime) Save() error {
	state := RuntimeState{
		Campaigns:  r.Campaigns.Snapshot(),
		Interlocks: interlock.SnapshotState(r.Interlocks, r.Arbiter),
		ChipFeed:   r.ChipFeed.Snapshot(),
		Digesters:  r.Digesters.Snapshot(),
		Quality:    r.Quality.Snapshot(),
		Liquor:     r.Liquor.Snapshot(),
		Book:       r.Book.Snapshot(),
	}
	_, err := r.Store.SaveSnapshot(state, r.now())
	return err
}

func (r *Runtime) Recover() error {
	if !r.Store.HasSnapshot() {
		return r.Campaigns.Recover()
	}
	var state RuntimeState
	if _, err := r.Store.LoadSnapshot(&state); err != nil {
		return fmt.Errorf("load runtime snapshot: %w", err)
	}
	if err := r.Campaigns.RestoreSnapshot(state.Campaigns); err != nil {
		return err
	}
	if err := interlock.RestoreState(r.Interlocks, r.Arbiter, state.Interlocks); err != nil {
		return err
	}
	if err := r.ChipFeed.Restore(state.ChipFeed); err != nil {
		return err
	}
	if err := r.Digesters.Restore(state.Digesters); err != nil {
		return err
	}
	if err := r.Quality.Restore(state.Quality); err != nil {
		return err
	}
	if err := r.Liquor.Restore(state.Liquor); err != nil {
		return err
	}
	r.Book.Restore(state.Book)
	return nil
}
