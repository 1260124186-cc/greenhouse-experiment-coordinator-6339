package service

import (
	"context"
	"strings"

	"greenhouse-experiment-coordinator/internal/domain"
)

type ObservationResult struct {
	Observation domain.Observation `json:"observation"`
	Alerts      []domain.Alert     `json:"alerts"`
	Trend       string             `json:"trend"`
}

func (s *Service) AddObservation(ctx context.Context, experimentID string, input domain.Observation) (ObservationResult, error) {
	ctx = domain.WithRequestPhase(ctx, "observation-persist")
	experiment, err := s.store.Get(ctx, experimentID)
	if err != nil {
		return ObservationResult{}, err
	}
	if !experiment.State.CanObserve() {
		return ObservationResult{}, domain.Forbidden("observations are only accepted while an experiment is running")
	}
	input.ID = s.ids.Next("obs")
	input.ExperimentID = experimentID
	input.Technician = strings.TrimSpace(input.Technician)
	if err := input.Validate(s.clock.Now()); err != nil {
		return ObservationResult{}, err
	}
	previous, err := s.store.Observations(ctx, experimentID)
	if err != nil {
		return ObservationResult{}, err
	}
	if err := s.validateObservationGap(experiment, previous, input); err != nil {
		return ObservationResult{}, err
	}
	storeCtx := domain.WithRequestPhase(ctx, "")
	if err := s.store.AddObservation(storeCtx, input); err != nil {
		return ObservationResult{}, err
	}
	all := append(previous, input)
	alerts, err := s.openFindings(storeCtx, experiment, all)
	if err != nil {
		return ObservationResult{}, err
	}
	return ObservationResult{Observation: input, Alerts: alerts, Trend: TrendLabel(all)}, nil
}

func (s *Service) validateObservationGap(experiment domain.Experiment, existing []domain.Observation, current domain.Observation) error {
	latest, ok := domain.LatestObservation(existing)
	if !ok {
		return nil
	}
	if current.ObservedAt.Before(latest.ObservedAt) {
		return domain.Invalid("observed_at", "observations must not move backwards in time")
	}
	if current.ObservedAt.Sub(latest.ObservedAt) < 5*60*1000*1000*1000 {
		return domain.Invalid("observed_at", "wait at least five minutes before another observation")
	}
	return nil
}

func (s *Service) openFindings(ctx context.Context, experiment domain.Experiment, observations []domain.Observation) ([]domain.Alert, error) {
	findings := Analyze(experiment, observations)
	alerts := make([]domain.Alert, 0, len(findings))
	for _, finding := range findings {
		alert := domain.Alert{ID: s.ids.Next("alert"), ExperimentID: experiment.ID, Code: finding.Code, Severity: finding.Severity, Message: finding.Message, CreatedAt: s.clock.Now()}
		stored, _, err := s.store.UpsertOpenAlert(ctx, alert)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, stored)
	}
	return alerts, nil
}

func (s *Service) Observations(ctx context.Context, experimentID string) ([]domain.Observation, error) {
	return s.store.Observations(ctx, experimentID)
}
