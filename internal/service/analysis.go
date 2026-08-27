package service

import (
	"greenhouse-experiment-coordinator/internal/domain"
)

type Finding struct {
	Code     string
	Severity string
	Message  string
}

func Analyze(experiment domain.Experiment, observations []domain.Observation) []Finding {
	if len(observations) == 0 {
		return nil
	}
	sorted := domain.SortObservations(observations)
	findings := make([]Finding, 0, 3)
	latest := sorted[len(sorted)-1]
	if latest.HealthScore < 45 {
		findings = append(findings, Finding{Code: "health_drop", Severity: "critical", Message: "latest observation has a critically low health score"})
	} else if latest.HealthScore < 65 {
		findings = append(findings, Finding{Code: "health_watch", Severity: "warning", Message: "latest observation needs a health follow-up"})
	}
	if !experiment.Protocol.IsTemperatureExpected(latest.Temperature) {
		findings = append(findings, Finding{Code: "temperature_outside_protocol", Severity: "warning", Message: "latest temperature is outside the protocol range"})
	}
	if len(sorted) >= 3 && stalledHeight(sorted[len(sorted)-3:]) {
		findings = append(findings, Finding{Code: "growth_stalled", Severity: "warning", Message: "three consecutive observations show no meaningful height growth"})
	}
	return findings
}

func stalledHeight(observations []domain.Observation) bool {
	if len(observations) < 3 {
		return false
	}
	first, last := observations[0].HeightCM, observations[len(observations)-1].HeightCM
	return last-first < 0.2
}

func TrendLabel(observations []domain.Observation) string {
	if len(observations) < 2 {
		return "insufficient_history"
	}
	values := domain.ObservationHeights(observations)
	change := values[len(values)-1] - values[0]
	if change > 1.5 {
		return "growing"
	}
	if change < 0 {
		return "declining"
	}
	return "steady"
}

func HealthBand(score float64) string {
	switch {
	case score >= 85:
		return "strong"
	case score >= 65:
		return "watch"
	case score >= 45:
		return "weak"
	default:
		return "critical"
	}
}
