package domain

import (
	"sort"
	"strings"
	"time"
)

type Observation struct {
	ID           string    `json:"id"`
	ExperimentID string    `json:"experiment_id"`
	Technician   string    `json:"technician"`
	ObservedAt   time.Time `json:"observed_at"`
	HeightCM     float64   `json:"height_cm"`
	LeafCount    int       `json:"leaf_count"`
	HealthScore  int       `json:"health_score"`
	Temperature  float64   `json:"temperature"`
	Notes        string    `json:"notes,omitempty"`
}

func (o Observation) Validate(now time.Time) error {
	if strings.TrimSpace(o.Technician) == "" {
		return Invalid("technician", "technician is required")
	}
	if o.ObservedAt.IsZero() {
		return Invalid("observed_at", "observed_at is required")
	}
	if o.ObservedAt.After(now.Add(10 * time.Minute)) {
		return Invalid("observed_at", "observation cannot be in the future")
	}
	if o.HeightCM <= 0 || o.HeightCM > 500 {
		return Invalid("height_cm", "height must be greater than 0 and at most 500")
	}
	if o.LeafCount < 0 || o.LeafCount > 1000 {
		return Invalid("leaf_count", "leaf count must be between 0 and 1000")
	}
	if o.HealthScore < 0 || o.HealthScore > 100 {
		return Invalid("health_score", "health score must be between 0 and 100")
	}
	if o.Temperature < -10 || o.Temperature > 60 {
		return Invalid("temperature", "temperature must be between -10 and 60")
	}
	if len(strings.TrimSpace(o.Notes)) > 500 {
		return Invalid("notes", "notes must be at most 500 characters")
	}
	return nil
}

func SortObservations(items []Observation) []Observation {
	copyItems := append([]Observation(nil), items...)
	sort.SliceStable(copyItems, func(i, j int) bool {
		return copyItems[i].ObservedAt.Before(copyItems[j].ObservedAt)
	})
	return copyItems
}

func LatestObservation(items []Observation) (Observation, bool) {
	if len(items) == 0 {
		return Observation{}, false
	}
	sorted := SortObservations(items)
	return sorted[len(sorted)-1], true
}

func ObservationHeights(items []Observation) []float64 {
	values := make([]float64, 0, len(items))
	for _, item := range SortObservations(items) {
		values = append(values, item.HeightCM)
	}
	return values
}

func ObservationHealth(items []Observation) []float64 {
	values := make([]float64, 0, len(items))
	for _, item := range SortObservations(items) {
		values = append(values, float64(item.HealthScore))
	}
	return values
}
