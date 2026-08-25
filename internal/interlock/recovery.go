package interlock

import (
	"fmt"
	"sort"
)

type State struct {
	Proofs []Proof `json:"proofs"`
	Leases []Lease `json:"leases"`
}

func SnapshotState(board *Board, arbiter *Arbiter) State {
	state := State{}
	for _, device := range board.Devices() {
		proof, ok := board.Proof(device)
		if ok {
			state.Proofs = append(state.Proofs, proof)
		}
	}
	arbiter.mu.Lock()
	for _, lease := range arbiter.leases {
		state.Leases = append(state.Leases, lease)
	}
	arbiter.mu.Unlock()
	sort.Slice(state.Leases, func(i, j int) bool {
		return state.Leases[i].Resource < state.Leases[j].Resource
	})
	return state
}

func RestoreState(board *Board, arbiter *Arbiter, state State) error {
	for _, proof := range state.Proofs {
		if err := board.Record(proof); err != nil {
			return fmt.Errorf("restore interlock proof: %w", err)
		}
	}
	if err := arbiter.Restore(state.Leases); err != nil {
		return fmt.Errorf("restore interlock leases: %w", err)
	}
	return nil
}
