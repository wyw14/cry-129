package washer

import (
	"context"
	"fmt"
	"time"
)

type Executor interface {
	Apply(context.Context, Step) error
	Safe(context.Context, Step) error
}

func Run(ctx context.Context, sequence Sequence, executor Executor, now func() time.Time) (Sequence, error) {
	if now == nil {
		now = time.Now
	}
	result := sequence.Clone()
	result.State = StepRunning
	for index := range result.Steps {
		select {
		case <-ctx.Done():
			result = cancelSequence(result, index, now, executor)
			return result, ctx.Err()
		default:
		}
		result.Current = index
		result.Steps[index].State = StepRunning
		result.Steps[index].StartedAt = now().UTC()
		if err := executor.Apply(ctx, result.Steps[index]); err != nil {
			// A cancel arriving mid-step surfaces as ctx.Err() from Apply.
			// Treat that as a shutdown rather than a process failure so the
			// partially-driven devices get a Safe reset instead of being
			// abandoned mid-cycle on a retired batch.
			if ctx.Err() != nil {
				result = cancelSequence(result, index, now, executor)
				return result, ctx.Err()
			}
			result = result.FailCurrent(err, now())
			return result, err
		}
		result.Steps[index].State = StepSucceeded
		result.Steps[index].FinishedAt = now().UTC()
	}
	result.Current = len(result.Steps)
	result.State = StepSucceeded
	result.CompletedAt = now().UTC()
	return result, nil
}

// cancelSequence marks the in-flight and pending steps as canceled and runs a
// Safe reset on every step that had been started or was about to run, so that
// devices driven by a retired batch (filtrate pump, shower banks) are returned
// to a safe state instead of continuing on their old cadence. Mirrors the
// pre-cancel Current so Sequence.Cancel walks the right tail of the steps.
func cancelSequence(sequence Sequence, index int, now func() time.Time, executor Executor) Sequence {
	result := sequence.Clone()
	result.Current = index
	result = result.Cancel(now())
	for safe := 0; safe <= index && safe < len(result.Steps); safe++ {
		if err := executor.Safe(context.Background(), result.Steps[safe]); err != nil {
			result.Steps[safe].Error = fmt.Sprintf("wash safe reset: %s", err)
		}
	}
	return result
}

type MemoryExecutor struct {
	Delay    time.Duration
	Failures map[string]error
	Applied  []string
	Safed    []string
}

func (e *MemoryExecutor) Apply(ctx context.Context, step Step) error {
	if e.Delay > 0 {
		timer := time.NewTimer(e.Delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	if err := e.Failures[step.Name]; err != nil {
		return err
	}
	e.Applied = append(e.Applied, step.Name)
	return nil
}

func (e *MemoryExecutor) Safe(ctx context.Context, step Step) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	e.Safed = append(e.Safed, step.Name)
	return nil
}
