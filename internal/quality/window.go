package quality

import (
	"fmt"
	"sort"
	"time"

	"pulpflow/internal/model"
)

type Window struct {
	Kind        model.MeasurementKind `json:"kind"`
	Minimum     float64               `json:"minimum"`
	Maximum     float64               `json:"maximum"`
	Dwell       time.Duration         `json:"dwell"`
	MaxGap      time.Duration         `json:"max_gap"`
	StartedAt   time.Time             `json:"started_at"`
	CompletedAt time.Time             `json:"completed_at"`
	Count       int                   `json:"count"`
}

func EvaluateWindow(kind model.MeasurementKind, measurements []model.Measurement, minimum, maximum float64, dwell, maxGap time.Duration) (Window, error) {
	if maximum <= minimum || dwell <= 0 || maxGap <= 0 {
		return Window{}, fmt.Errorf("quality window configuration is invalid")
	}
	matching := make([]model.Measurement, 0, len(measurements))
	for _, measurement := range measurements {
		if measurement.Kind == kind {
			matching = append(matching, measurement)
		}
	}
	if len(matching) == 0 {
		return Window{}, fmt.Errorf("quality window has no matching measurements")
	}
	sort.Slice(matching, func(i, j int) bool {
		return matching[i].ObservedAt.Before(matching[j].ObservedAt)
	})
	window := Window{Kind: kind, Minimum: minimum, Maximum: maximum, Dwell: dwell, MaxGap: maxGap}
	var start time.Time
	var previous time.Time
	for _, measurement := range matching {
		within := measurement.Value >= minimum && measurement.Value <= maximum
		gap := time.Duration(0)
		if !previous.IsZero() {
			gap = measurement.ObservedAt.Sub(previous)
		}
		if !within || (!previous.IsZero() && gap > maxGap) {
			start = time.Time{}
			window.Count = 0
		}
		if within {
			if start.IsZero() {
				start = measurement.ObservedAt
			}
			window.Count++
			window.StartedAt = start
			if measurement.ObservedAt.Sub(start) >= dwell {
				window.CompletedAt = measurement.ObservedAt
				return window, nil
			}
		}
		previous = measurement.ObservedAt
	}
	return window, fmt.Errorf("quality window dwell is incomplete")
}

func ResidualWindow(measurements []model.Measurement, dwell, maxGap time.Duration) (Window, error) {
	return EvaluateWindow(model.MeasurementResidual, measurements, 0.2, 0.8, dwell, maxGap)
}

func CookProfileWindow(measurements []model.Measurement) error {
	kinds := map[model.MeasurementKind]bool{}
	for _, measurement := range measurements {
		kinds[measurement.Kind] = true
	}
	for _, kind := range []model.MeasurementKind{model.MeasurementTemperature, model.MeasurementPressure, model.MeasurementAlkali} {
		if !kinds[kind] {
			return fmt.Errorf("cook profile lacks %s", kind)
		}
	}
	return nil
}
