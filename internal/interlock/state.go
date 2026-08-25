package interlock

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type DeviceState string

const (
	DeviceUnknown DeviceState = "unknown"
	DeviceStopped DeviceState = "stopped"
	DeviceRunning DeviceState = "running"
	DeviceOpen    DeviceState = "open"
	DeviceClosed  DeviceState = "closed"
	DevicePending DeviceState = "pending"
	DeviceFailed  DeviceState = "failed"
)

type Proof struct {
	Device     string      `json:"device"`
	State      DeviceState `json:"state"`
	Epoch      uint64      `json:"epoch"`
	ObservedAt time.Time   `json:"observed_at"`
	Detail     string      `json:"detail,omitempty"`
}

func (p Proof) ValidFor(device string, epoch uint64, state DeviceState) bool {
	return p.Device == device && p.Epoch == epoch && p.State == state && !p.ObservedAt.IsZero()
}

type Board struct {
	mu     sync.RWMutex
	proofs map[string]Proof
	alarms map[string]string
}

func NewBoard() *Board {
	return &Board{proofs: map[string]Proof{}, alarms: map[string]string{}}
}

func (b *Board) Record(proof Proof) error {
	if proof.Device == "" || proof.Epoch == 0 || proof.ObservedAt.IsZero() {
		return fmt.Errorf("interlock proof is incomplete")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	current, exists := b.proofs[proof.Device]
	if exists && proof.Epoch < current.Epoch {
		return fmt.Errorf("proof epoch %d is older than %d", proof.Epoch, current.Epoch)
	}
	b.proofs[proof.Device] = proof
	if proof.State == DeviceFailed {
		b.alarms[proof.Device] = proof.Detail
	} else {
		delete(b.alarms, proof.Device)
	}
	return nil
}

func (b *Board) Proof(device string) (Proof, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	proof, ok := b.proofs[device]
	return proof, ok
}

func (b *Board) Alarms() map[string]string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make(map[string]string, len(b.alarms))
	for device, message := range b.alarms {
		result[device] = message
	}
	return result
}

func (b *Board) Devices() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]string, 0, len(b.proofs))
	for device := range b.proofs {
		result = append(result, device)
	}
	sort.Strings(result)
	return result
}
