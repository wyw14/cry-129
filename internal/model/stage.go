package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Stage string

const (
	StageCharging  Stage = "charging"
	StageCooking   Stage = "cooking"
	StageBlowing   Stage = "blowing"
	StageWashing   Stage = "washing"
	StageBleaching Stage = "bleaching"
	StageReleased  Stage = "released"
	StageAborted   Stage = "aborted"
)

var stageOrder = map[Stage]int{
	StageCharging:  0,
	StageCooking:   1,
	StageBlowing:   2,
	StageWashing:   3,
	StageBleaching: 4,
	StageReleased:  5,
	StageAborted:   6,
}

func (s Stage) Valid() bool {
	_, ok := stageOrder[s]
	return ok
}

func (s Stage) Terminal() bool {
	return s == StageReleased || s == StageAborted
}

func (s Stage) CanMoveTo(next Stage) bool {
	if !s.Valid() || !next.Valid() || s.Terminal() {
		return false
	}
	if next == StageAborted {
		return true
	}
	return stageOrder[next] == stageOrder[s]+1
}

func (s Stage) RequireTransition(next Stage) error {
	if !s.CanMoveTo(next) {
		return fmt.Errorf("stage transition %s to %s is not allowed", s, next)
	}
	return nil
}

type Interval struct {
	ID        uuid.UUID `json:"id"`
	Line      string    `json:"line"`
	StartChip int64     `json:"start_chip"`
	EndChip   int64     `json:"end_chip"`
	OpenedAt  time.Time `json:"opened_at"`
}

func NewInterval(line string, startChip, endChip int64, now time.Time) (Interval, error) {
	if line == "" {
		return Interval{}, fmt.Errorf("line is required")
	}
	if startChip < 0 || endChip <= startChip {
		return Interval{}, fmt.Errorf("invalid chip interval %d:%d", startChip, endChip)
	}
	return Interval{
		ID:        uuid.New(),
		Line:      line,
		StartChip: startChip,
		EndChip:   endChip,
		OpenedAt:  now.UTC(),
	}, nil
}

func (i Interval) Contains(position int64) bool {
	return position >= i.StartChip && position < i.EndChip
}

func (i Interval) Size() int64 {
	return i.EndChip - i.StartChip
}
