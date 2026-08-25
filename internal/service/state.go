package service

import (
	"sort"
	"sync"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

type OperationBook struct {
	mu         sync.RWMutex
	operations map[uuid.UUID]model.Operation
	incidents  map[uuid.UUID]model.Incident
}

func NewOperationBook() *OperationBook {
	return &OperationBook{operations: map[uuid.UUID]model.Operation{}, incidents: map[uuid.UUID]model.Incident{}}
}

func (b *OperationBook) PutOperation(operation model.Operation) {
	b.mu.Lock()
	b.operations[operation.ID] = operation.Clone()
	b.mu.Unlock()
}

func (b *OperationBook) Operation(id uuid.UUID) (model.Operation, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	operation, ok := b.operations[id]
	return operation.Clone(), ok
}

func (b *OperationBook) Operations() []model.Operation {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]model.Operation, 0, len(b.operations))
	for _, operation := range b.operations {
		result = append(result, operation.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].StartedAt.After(result[j].StartedAt)
	})
	return result
}

func (b *OperationBook) PutIncident(incident model.Incident) {
	b.mu.Lock()
	b.incidents[incident.ID] = incident
	b.mu.Unlock()
}

func (b *OperationBook) ResolveIncident(id uuid.UUID, incident model.Incident) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.incidents[id]; !ok {
		return false
	}
	b.incidents[id] = incident
	return true
}

func (b *OperationBook) Incidents() []model.Incident {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]model.Incident, 0, len(b.incidents))
	for _, incident := range b.incidents {
		result = append(result, incident)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ObservedAt.After(result[j].ObservedAt)
	})
	return result
}

type BookState struct {
	Operations []model.Operation `json:"operations"`
	Incidents  []model.Incident  `json:"incidents"`
}

func (b *OperationBook) Snapshot() BookState {
	return BookState{Operations: b.Operations(), Incidents: b.Incidents()}
}

func (b *OperationBook) Restore(state BookState) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.operations = make(map[uuid.UUID]model.Operation, len(state.Operations))
	b.incidents = make(map[uuid.UUID]model.Incident, len(state.Incidents))
	for _, operation := range state.Operations {
		b.operations[operation.ID] = operation.Clone()
	}
	for _, incident := range state.Incidents {
		b.incidents[incident.ID] = incident
	}
}
