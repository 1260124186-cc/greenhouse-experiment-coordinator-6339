package domain

import "time"

type Summary struct {
	ExperimentID       string     `json:"experiment_id"`
	State              State      `json:"state"`
	ObservationCount   int        `json:"observation_count"`
	AverageHeightCM    float64    `json:"average_height_cm"`
	AverageHealth      float64    `json:"average_health"`
	HeightChangeCM     float64    `json:"height_change_cm"`
	OpenAlertCount     int        `json:"open_alert_count"`
	LatestObservedAt   *time.Time `json:"latest_observed_at,omitempty"`
	NextObservationDue *time.Time `json:"next_observation_due,omitempty"`
	Readiness          string     `json:"readiness"`
}

func BuildSummary(experiment Experiment, observations []Observation, alerts []Alert) Summary {
	heights := ObservationHeights(observations)
	health := ObservationHealth(observations)
	summary := Summary{ExperimentID: experiment.ID, State: experiment.State, ObservationCount: len(observations), AverageHeightCM: round(average(heights)), AverageHealth: round(average(health))}
	if len(heights) > 1 {
		summary.HeightChangeCM = round(heights[len(heights)-1] - heights[0])
	}
	for _, alert := range alerts {
		if alert.IsOpen() {
			summary.OpenAlertCount++
		}
	}
	if latest, ok := LatestObservation(observations); ok {
		observed := latest.ObservedAt
		due := experiment.Protocol.DueAfter(observed)
		summary.LatestObservedAt = &observed
		summary.NextObservationDue = &due
	}
	summary.Readiness = readiness(experiment, summary)
	return summary
}

func readiness(experiment Experiment, summary Summary) string {
	if experiment.State == Closed {
		return "archived"
	}
	if summary.OpenAlertCount > 0 {
		return "needs_alert_review"
	}
	if summary.ObservationCount < experiment.Protocol.MinimumSamples {
		return "needs_more_observations"
	}
	if experiment.State == Running {
		return "ready_for_review"
	}
	if experiment.State == Reviewing {
		return "ready_to_close"
	}
	return "not_started"
}

func SummaryHealthy(summary Summary) bool {
	return summary.AverageHealth >= 70 && summary.OpenAlertCount == 0 && summary.ObservationCount > 0
}
