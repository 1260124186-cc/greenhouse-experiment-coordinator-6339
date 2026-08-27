package store

import "greenhouse-experiment-coordinator/internal/domain"

func cloneExperiment(value domain.Experiment) domain.Experiment {
	copyValue := value
	copyValue.CultureBatches = append([]string(nil), value.CultureBatches...)
	if value.StartedAt != nil {
		moment := *value.StartedAt
		copyValue.StartedAt = &moment
	}
	if value.ClosedAt != nil {
		moment := *value.ClosedAt
		copyValue.ClosedAt = &moment
	}
	return copyValue
}

func cloneObservation(value domain.Observation) domain.Observation { return value }

func cloneAlert(value domain.Alert) domain.Alert {
	copyValue := value
	if value.AcknowledgedAt != nil {
		moment := *value.AcknowledgedAt
		copyValue.AcknowledgedAt = &moment
	}
	return copyValue
}

func cloneObservations(values []domain.Observation) []domain.Observation {
	result := make([]domain.Observation, 0, len(values))
	for _, value := range values {
		result = append(result, cloneObservation(value))
	}
	return result
}

func cloneAlerts(values []domain.Alert) []domain.Alert {
	result := make([]domain.Alert, 0, len(values))
	for _, value := range values {
		result = append(result, cloneAlert(value))
	}
	return result
}
