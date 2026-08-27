package store

import (
	"context"

	"greenhouse-experiment-coordinator/internal/domain"
)

type MaintenanceSnapshot struct {
	Events          []string       `json:"events"`
	Alerts          []domain.Alert `json:"alerts"`
	ObservationCopy int            `json:"observation_copy"`
}

func (s *Store) MaintenanceSnapshot(ctx context.Context, experimentID string) (MaintenanceSnapshot, error) {
	observations, err := s.Observations(ctx, experimentID)
	if err != nil {
		return MaintenanceSnapshot{}, err
	}
	alerts, err := s.Alerts(ctx, experimentID)
	if err != nil {
		return MaintenanceSnapshot{}, err
	}
	if err := s.ReplaceObservations(ctx, experimentID, observations); err != nil {
		return MaintenanceSnapshot{}, err
	}
	events, err := s.EventKinds(ctx, experimentID)
	if err != nil {
		return MaintenanceSnapshot{}, err
	}
	return MaintenanceSnapshot{Events: events, Alerts: cloneAlerts(alerts), ObservationCopy: len(observations)}, nil
}
