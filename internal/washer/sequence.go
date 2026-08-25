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
			result.Current = index
			result = result.Cancel(now())
			for _, step := range result.Steps[:index+1] {
				if err := executor.Safe(context.Background(), step); err != nil {
					return result, fmt.Errorf("wash safe reset: %w", err)
				}
			}
			return result, ctx.Err()
		default:
		}
		result.Current = index
		result.Steps[index].State = StepRunning
		result.Steps[index].StartedAt = now().UTC()
		if err := executor.Apply(ctx, result.Steps[index]); err != nil {
			result.Steps[index].State = StepWaiting
			result.Steps[index].Error = err.Error()
			result.Steps[index].FinishedAt = now().UTC()
			continue
		}
		result.Steps[index].State = StepSucceeded
		result.Steps[index].FinishedAt = now().UTC()
	}
	result.Current = len(result.Steps)
	result.State = StepSucceeded
	result.CompletedAt = now().UTC()
	return result, nil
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
