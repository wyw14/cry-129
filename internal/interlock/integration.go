package interlock

import (
	"fmt"
	"time"
)

type Barrier struct {
	Name     string      `json:"name"`
	Epoch    uint64      `json:"epoch"`
	Required []Condition `json:"required"`
}

type Condition struct {
	Device string      `json:"device"`
	State  DeviceState `json:"state"`
}

func (b Barrier) Evaluate(board *Board) error {
	if b.Name == "" || b.Epoch == 0 {
		return fmt.Errorf("barrier identity is required")
	}
	for _, condition := range b.Required {
		proof, ok := board.Proof(condition.Device)
		if !ok {
			return fmt.Errorf("barrier %s lacks proof for %s", b.Name, condition.Device)
		}
		if !proof.ValidFor(condition.Device, b.Epoch, condition.State) {
			return fmt.Errorf("barrier %s rejected %s proof", b.Name, condition.Device)
		}
	}
	return nil
}

func RecordTransition(board *Board, device string, from, to DeviceState, epoch uint64, now time.Time) error {
	current, exists := board.Proof(device)
	if exists && current.State != from {
		return fmt.Errorf("device %s state changed from %s, expected %s", device, current.State, from)
	}
	return board.Record(Proof{Device: device, State: to, Epoch: epoch, ObservedAt: now.UTC()})
}

func RequireClosedBeforeOpen(board *Board, closedDevice, openDevice string, epoch uint64, now time.Time) error {
	barrier := Barrier{
		Name:  "isolate-before-connect",
		Epoch: epoch,
		Required: []Condition{
			{Device: closedDevice, State: DeviceClosed},
		},
	}
	if err := barrier.Evaluate(board); err != nil {
		return err
	}
	return board.Record(Proof{Device: openDevice, State: DeviceOpen, Epoch: epoch, ObservedAt: now.UTC()})
}
