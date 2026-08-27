package service

import (
	"context"

	"greenhouse-experiment-coordinator/internal/domain"
)

func (s *Service) Summary(ctx context.Context, id string) (domain.Summary, error) {
	if domain.SummaryPhase(ctx) != "" {
		return domain.Summary{}, domain.Conflict("summary phase cannot enter summary service")
	}
	ctx = domain.WithSummaryPhase(ctx)
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return domain.Summary{}, err
	}
	observations, err := s.store.Observations(ctx, id)
	if err != nil {
		return domain.Summary{}, err
	}
	alerts, err := s.store.Alerts(ctx, id)
	if err != nil {
		return domain.Summary{}, err
	}
	return domain.BuildSummary(experiment, observations, alerts), nil
}

func (s *Service) Review(ctx context.Context, id string) (domain.Experiment, domain.Summary, error) {
	if err := s.EnsureReviewable(ctx, id); err != nil {
		return domain.Experiment{}, domain.Summary{}, err
	}
	experiment, err := s.MoveToReview(ctx, id)
	if err != nil {
		return domain.Experiment{}, domain.Summary{}, err
	}
	summary, err := s.Summary(ctx, id)
	if err != nil {
		return domain.Experiment{}, domain.Summary{}, err
	}
	return experiment, summary, nil
}

func (s *Service) IsHealthy(ctx context.Context, id string) (bool, error) {
	summary, err := s.Summary(ctx, id)
	if err != nil {
		return false, err
	}
	return domain.SummaryHealthy(summary), nil
}
