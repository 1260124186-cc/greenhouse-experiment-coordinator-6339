package store

import (
	"context"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
)

func (s *Store) AddObservation(ctx context.Context, observation domain.Observation) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	if phase := domain.RequestPhase(ctx); phase != "" {
		return domain.Conflict("observation request phase " + phase + " is not valid for storage")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.experiments[observation.ExperimentID]; !ok {
		return domain.Missing("experiment", observation.ExperimentID)
	}
	items := s.observations[observation.ExperimentID]
	for _, existing := range items {
		if existing.ID == observation.ID {
			return domain.Conflict("observation id already exists")
		}
	}
	s.observations[observation.ExperimentID] = append(items, cloneObservation(observation))
	s.events = append(s.events, NewEvent("observation_added", observation.ExperimentID, len(items)+1, time.Now().UTC()))
	return nil
}

func (s *Store) Observations(ctx context.Context, experimentID string) ([]domain.Observation, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.experiments[experimentID]; !ok {
		return nil, domain.Missing("experiment", experimentID)
	}
	return cloneObservations(s.observations[experimentID]), nil
}

func (s *Store) ObservationCount(ctx context.Context, experimentID string) (int, error) {
	items, err := s.Observations(ctx, experimentID)
	if err != nil {
		return 0, err
	}
	return len(items), nil
}

func (s *Store) ReplaceObservations(ctx context.Context, experimentID string, values []domain.Observation) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.experiments[experimentID]; !ok {
		return domain.Missing("experiment", experimentID)
	}
	s.observations[experimentID] = cloneObservations(values)
	return nil
}
