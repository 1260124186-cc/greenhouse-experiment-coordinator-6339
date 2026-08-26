package service

import (
	"context"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
)

type OperationalDiagnostics struct {
	IDsGenerated       uint64             `json:"ids_generated"`
	IDPrefix           string             `json:"id_prefix"`
	Experiment         domain.Diagnostics `json:"experiment"`
	Maintenance        any                `json:"maintenance"`
	HasCriticalAlert   bool               `json:"has_critical_alert"`
	IsHealthy          bool               `json:"is_healthy"`
	Readiness          string             `json:"readiness"`
	NeedsObservation   bool               `json:"needs_observation"`
	AlertCodes         []string           `json:"alert_codes"`
	NextObservationDue string             `json:"next_observation_due"`
}

func (s *Service) Diagnostics(ctx context.Context, id, batch string) (OperationalDiagnostics, error) {
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	observations, err := s.store.Observations(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	alerts, err := s.store.Alerts(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	maintenance, err := s.store.MaintenanceSnapshot(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	critical, err := s.HasCriticalAlert(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	healthy, err := s.IsHealthy(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	readiness, err := s.ExperimentReadiness(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	needed, err := s.NeedsObservation(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	codes, err := s.AlertCodes(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	due, err := s.NextDue(ctx, id)
	if err != nil {
		return OperationalDiagnostics{}, err
	}
	return OperationalDiagnostics{IDsGenerated: s.ids.Snapshot(), IDPrefix: s.ids.Prefix(), Experiment: domain.DiagnoseExperiment(experiment, observations, alerts, batch, s.clock.Now()), Maintenance: maintenance, HasCriticalAlert: critical, IsHealthy: healthy, Readiness: readiness, NeedsObservation: needed, AlertCodes: codes, NextObservationDue: due.Format(time.RFC3339)}, nil
}
