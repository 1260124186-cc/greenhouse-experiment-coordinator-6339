package service

import (
	"context"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

type Clock interface{ Now() time.Time }
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }

type Service struct {
	store *store.Store
	clock Clock
	ids   *IDGenerator
}

func New(st *store.Store, clock Clock) *Service {
	if clock == nil {
		clock = SystemClock{}
	}
	return &Service{store: st, clock: clock, ids: NewIDGenerator("gh", clock.Now)}
}

func (s *Service) Health(ctx context.Context) map[string]string {
	return map[string]string{"status": "ok", "time": s.clock.Now().Format(time.RFC3339)}
}

func (s *Service) Store() *store.Store { return s.store }

func (s *Service) Create(ctx context.Context, input domain.CreateExperiment) (domain.Experiment, error) {
	if err := input.Validate(); err != nil {
		return domain.Experiment{}, err
	}
	experiment := domain.NewExperiment(s.ids.Next("exp"), input, s.clock.Now())
	if err := s.store.Create(ctx, experiment); err != nil {
		return domain.Experiment{}, err
	}
	return experiment, nil
}

func (s *Service) Get(ctx context.Context, id string) (domain.Experiment, error) {
	if domain.DetailPhase(ctx) != "" {
		return domain.Experiment{}, domain.Conflict("detail phase cannot enter experiment service")
	}
	ctx = domain.WithDetailPhase(ctx)
	return s.store.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, filter store.Filter) ([]domain.Experiment, error) {
	filter.Limit = store.NormalizeLimit(filter.Limit)
	items, err := s.store.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return store.ApplyLimit(items, filter.Limit), nil
}
