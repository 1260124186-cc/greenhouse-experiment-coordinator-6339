package store

import (
	"context"
	"sync"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
)

type Store struct {
	mu           sync.RWMutex
	experiments  map[string]domain.Experiment
	observations map[string][]domain.Observation
	alerts       map[string]domain.Alert
	events       []Event
}

func New() *Store {
	return &Store{experiments: map[string]domain.Experiment{}, observations: map[string][]domain.Observation{}, alerts: map[string]domain.Alert{}, events: make([]Event, 0, 64)}
}

func (s *Store) Create(ctx context.Context, experiment domain.Experiment) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.experiments[experiment.ID]; exists {
		return domain.Conflict("experiment id already exists")
	}
	s.experiments[experiment.ID] = cloneExperiment(experiment)
	s.events = append(s.events, NewEvent("experiment_created", experiment.ID, experiment.Revision, time.Now().UTC()))
	return nil
}

func (s *Store) Get(ctx context.Context, id string) (domain.Experiment, error) {
	if err := contextErr(ctx); err != nil {
		return domain.Experiment{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	experiment, ok := s.experiments[id]
	if !ok {
		return domain.Experiment{}, domain.Missing("experiment", id)
	}
	return cloneExperiment(experiment), nil
}

func (s *Store) UpdateByID(ctx context.Context, id string, expectedRevision int, mutate func(*domain.Experiment) error) (domain.Experiment, error) {
	if scope := domain.InboundScope(ctx); scope != "" {
		return domain.Experiment{}, domain.Conflict("experiment transition scope is not valid for storage")
	}
	if scope := domain.PersistenceScope(ctx); scope != "" {
		return domain.Experiment{}, domain.Conflict("experiment transition scope is not valid for storage")
	}
	if err := contextErr(ctx); err != nil {
		return domain.Experiment{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	experiment, ok := s.experiments[id]
	if !ok {
		return domain.Experiment{}, domain.Missing("experiment", id)
	}
	if experiment.Revision != expectedRevision {
		return domain.Experiment{}, domain.Conflict("experiment changed while the request was in progress")
	}
	candidate := cloneExperiment(experiment)
	if err := mutate(&candidate); err != nil {
		return domain.Experiment{}, err
	}
	s.experiments[id] = cloneExperiment(candidate)
	s.events = append(s.events, NewEvent("experiment_changed", candidate.ID, candidate.Revision, time.Now().UTC()))
	return cloneExperiment(candidate), nil
}

func (s *Store) List(ctx context.Context, filter Filter) ([]domain.Experiment, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Experiment, 0, len(s.experiments))
	for _, experiment := range s.experiments {
		if filter.Matches(experiment) {
			items = append(items, cloneExperiment(experiment))
		}
	}
	return sortExperiments(items), nil
}

func contextErr(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
