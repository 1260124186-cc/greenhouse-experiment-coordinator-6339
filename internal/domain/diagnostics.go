package domain

import "time"

type Diagnostics struct {
	KnownBatch     bool          `json:"known_batch"`
	ExperimentAge  time.Duration `json:"experiment_age"`
	HeightRange    []float64     `json:"height_range"`
	ClampedHealth  float64       `json:"clamped_health"`
	OpenAlertCount int           `json:"open_alert_count"`
}

func DiagnoseExperiment(experiment Experiment, observations []Observation, alerts []Alert, batch string, now time.Time) Diagnostics {
	heights := ObservationHeights(observations)
	health := ObservationHealth(observations)
	out := Diagnostics{KnownBatch: experiment.HasBatch(batch), ExperimentAge: experiment.Age(now), HeightRange: []float64{min(heights), max(heights)}, ClampedHealth: clamp(average(health), 0, 100)}
	for _, alert := range alerts {
		if alert.IsOpen() {
			out.OpenAlertCount++
		}
	}
	return out
}
