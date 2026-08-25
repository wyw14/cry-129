package washer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestWashStagePreservesDisplacementValveTimeout(t *testing.T) {
	executor := &MemoryExecutor{Failures: map[string]error{"valve": errors.New("timeout")}}
	sequence, err := NewSequence(uuid.New(), 1, []Step{{Name: "valve", Device: "V1"}, {Name: "pump", Device: "P1"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	result, runErr := Run(context.Background(), sequence, executor, time.Now)
	if runErr == nil || result.State != StepFailed {
		t.Fatalf("sequence = %#v, err = %v", result, runErr)
	}
}
