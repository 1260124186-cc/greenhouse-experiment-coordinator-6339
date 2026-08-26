package service

import (
	"context"

	"greenhouse-experiment-coordinator/internal/domain"
)

func (s *Service) Start(ctx context.Context, id string) (domain.Experiment, error) {
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return domain.Experiment{}, err
	}
	return s.store.UpdateByID(ctx, id, experiment.Revision, func(candidate *domain.Experiment) error { return candidate.Start(s.clock.Now()) })
}

func (s *Service) MoveToReview(ctx context.Context, id string) (domain.Experiment, error) {
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return domain.Experiment{}, err
	}
	observations, err := s.store.Observations(ctx, id)
	if err != nil {
		return domain.Experiment{}, err
	}
	if len(observations) < experiment.Protocol.MinimumSamples {
		return domain.Experiment{}, domain.Forbidden("cannot review before minimum observations are collected")
	}
	return s.store.UpdateByID(ctx, id, experiment.Revision, func(candidate *domain.Experiment) error { return candidate.MoveToReview() })
}

func (s *Service) Close(ctx context.Context, id string) (domain.Experiment, error) {
	if err := s.store.ValidateInboundScope(ctx); err != nil {
		return domain.Experiment{}, err
	}
	ctx = domain.WithPersistenceScope(ctx, "archive-transition")
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return domain.Experiment{}, err
	}
	observations, err := s.store.Observations(ctx, id)
	if err != nil {
		return domain.Experiment{}, err
	}
	if len(observations) < experiment.Protocol.MinimumSamples {
		return domain.Experiment{}, domain.Forbidden("cannot close before minimum observations are collected")
	}
	open, err := s.store.OpenAlertCount(ctx, id)
	if err != nil {
		return domain.Experiment{}, err
	}
	if open > 0 {
		return domain.Experiment{}, domain.Forbidden("cannot close while alerts remain unacknowledged")
	}
	return s.store.UpdateByID(ctx, id, experiment.Revision, func(candidate *domain.Experiment) error { return candidate.Close(s.clock.Now()) })
}

func (s *Service) EnsureReviewable(ctx context.Context, id string) error {
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if !experiment.State.CanReview() {
		return domain.Forbidden("experiment is not ready for review")
	}
	return nil
}
