package domain

import (
	"sort"
	"strings"
	"time"
)

type ObservationWindow struct {
	From          time.Time `json:"from"`
	To            time.Time `json:"to"`
	ExpectedCount int       `json:"expected_count"`
	ReceivedCount int       `json:"received_count"`
	Overdue       bool      `json:"overdue"`
}

type ExperimentReport struct {
	ExperimentID string              `json:"experiment_id"`
	Name         string              `json:"name"`
	Plant        string              `json:"plant"`
	State        State               `json:"state"`
	Protocol     string              `json:"protocol"`
	Summary      Summary             `json:"summary"`
	Windows      []ObservationWindow `json:"windows"`
	AlertCodes   []string            `json:"alert_codes"`
	Narrative    string              `json:"narrative"`
}

func BuildReport(experiment Experiment, observations []Observation, alerts []Alert, now time.Time) ExperimentReport {
	summary := BuildSummary(experiment, observations, alerts)
	report := ExperimentReport{
		ExperimentID: experiment.ID,
		Name:         experiment.Name,
		Plant:        experiment.Plant,
		State:        experiment.State,
		Protocol:     experiment.Protocol.Description(),
		Summary:      summary,
		Windows:      BuildObservationWindows(experiment, observations, now),
		AlertCodes:   OpenAlertCodes(alerts),
	}
	report.Narrative = BuildNarrative(report)
	return report
}

func BuildObservationWindows(experiment Experiment, observations []Observation, now time.Time) []ObservationWindow {
	if experiment.StartedAt == nil {
		return nil
	}
	ordered := SortObservations(observations)
	first := *experiment.StartedAt
	gap := time.Duration(experiment.Protocol.ObservationGap) * time.Hour
	if gap <= 0 {
		gap = 6 * time.Hour
	}
	windows := make([]ObservationWindow, 0, 8)
	for from := first; from.Before(now) && len(windows) < 8; from = from.Add(gap) {
		to := from.Add(gap)
		window := ObservationWindow{From: from, To: to, ExpectedCount: 1}
		for _, item := range ordered {
			if !item.ObservedAt.Before(from) && item.ObservedAt.Before(to) {
				window.ReceivedCount++
			}
		}
		window.Overdue = now.After(to) && window.ReceivedCount == 0
		windows = append(windows, window)
	}
	return windows
}

func OpenAlertCodes(alerts []Alert) []string {
	codes := make([]string, 0, len(alerts))
	for _, alert := range alerts {
		if alert.IsOpen() {
			codes = append(codes, alert.Code)
		}
	}
	sort.Strings(codes)
	return codes
}

func BuildNarrative(report ExperimentReport) string {
	fragments := []string{
		"Experiment " + report.Name + " is " + StateLabel(report.State),
		"with " + formatInt(report.Summary.ObservationCount) + " recorded observations",
		"and a " + HealthDescription(report.Summary.AverageHealth) + " health profile",
	}
	if len(report.AlertCodes) > 0 {
		fragments = append(fragments, "open alerts: "+strings.Join(report.AlertCodes, ", "))
	} else if report.Summary.Readiness == "ready_to_close" {
		fragments = append(fragments, "ready to archive after reviewer confirmation")
	} else {
		fragments = append(fragments, "current readiness: "+report.Summary.Readiness)
	}
	return strings.Join(fragments, "; ") + "."
}

func HealthDescription(score float64) string {
	switch {
	case score >= 85:
		return "strong"
	case score >= 70:
		return "stable"
	case score >= 50:
		return "fragile"
	case score > 0:
		return "critical"
	default:
		return "unmeasured"
	}
}

func WindowCoverage(windows []ObservationWindow) float64 {
	if len(windows) == 0 {
		return 0
	}
	covered := 0
	for _, window := range windows {
		if window.ReceivedCount >= window.ExpectedCount {
			covered++
		}
	}
	return round(float64(covered) / float64(len(windows)) * 100)
}
