package service

import (
	"context"
	"sort"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

type ObservationPlan struct {
	ExperimentID string    `json:"experiment_id"`
	DueAt        time.Time `json:"due_at"`
	Overdue      bool      `json:"overdue"`
	Reason       string    `json:"reason"`
}

func (s *Service) ObservationPlan(ctx context.Context, filter store.Filter) ([]ObservationPlan, error) {
	experiments, err := s.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	plans := make([]ObservationPlan, 0, len(experiments))
	for _, experiment := range experiments {
		if !experiment.State.CanObserve() {
			continue
		}
		observations, err := s.store.Observations(ctx, experiment.ID)
		if err != nil {
			return nil, err
		}
		due, reason := plannedDue(experiment, observations, now)
		plans = append(plans, ObservationPlan{ExperimentID: experiment.ID, DueAt: due, Overdue: now.After(due), Reason: reason})
	}
	sort.SliceStable(plans, func(left, right int) bool { return plans[left].DueAt.Before(plans[right].DueAt) })
	return plans, nil
}

func plannedDue(experiment domain.Experiment, observations []domain.Observation, now time.Time) (time.Time, string) {
	latest, ok := domain.LatestObservation(observations)
	if !ok {
		if experiment.StartedAt != nil {
			return experiment.Protocol.DueAfter(*experiment.StartedAt), "first observation window"
		}
		return now, "experiment has no start timestamp"
	}
	return experiment.Protocol.DueAfter(latest.ObservedAt), "protocol observation interval"
}

func (s *Service) NextDue(ctx context.Context, id string) (time.Time, error) {
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return time.Time{}, err
	}
	observations, err := s.store.Observations(ctx, id)
	if err != nil {
		return time.Time{}, err
	}
	due, _ := plannedDue(experiment, observations, s.clock.Now())
	return due, nil
}
