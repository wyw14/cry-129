package sensor

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/model"
)

type Receiver struct {
	mu       sync.Mutex
	store    *Store
	sources  map[string]uuid.UUID
	lastSeen map[uuid.UUID]time.Time
	now      func() time.Time
}

func NewReceiver(store *Store, now func() time.Time) *Receiver {
	if now == nil {
		now = time.Now
	}
	return &Receiver{
		store:    store,
		sources:  map[string]uuid.UUID{},
		lastSeen: map[uuid.UUID]time.Time{},
		now:      now,
	}
}

func (r *Receiver) RegisterSource(name string) (uuid.UUID, error) {
	if name == "" {
		return uuid.Nil, fmt.Errorf("source name is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if source, exists := r.sources[name]; exists {
		return source, nil
	}
	source := uuid.New()
	r.sources[name] = source
	return source, nil
}

func (r *Receiver) Receive(campaign model.Campaign, sourceName string, kind model.MeasurementKind, value float64, unit string, observedAt time.Time) (model.Measurement, error) {
	r.mu.Lock()
	source, exists := r.sources[sourceName]
	if !exists {
		r.mu.Unlock()
		return model.Measurement{}, fmt.Errorf("sensor source %s is not registered", sourceName)
	}
	last := r.lastSeen[source]
	if !last.IsZero() && observedAt.Before(last) {
		r.mu.Unlock()
		return model.Measurement{}, fmt.Errorf("sensor observation is older than source cursor")
	}
	r.lastSeen[source] = observedAt.UTC()
	r.mu.Unlock()
	return model.NewMeasurement(campaign, source, kind, value, unit, observedAt, r.now())
}

func (r *Receiver) SubmitSample(campaign model.Campaign, measurements []model.Measurement) (Sample, error) {
	sample, err := NewSample(campaign, measurements, r.now())
	if err != nil {
		return Sample{}, err
	}
	if err := r.store.Put(sample); err != nil {
		return Sample{}, err
	}
	return sample, nil
}

func (r *Receiver) Source(name string) (uuid.UUID, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	source, ok := r.sources[name]
	return source, ok
}
