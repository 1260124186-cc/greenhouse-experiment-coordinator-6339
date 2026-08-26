package store

import (
	"context"

	"greenhouse-experiment-coordinator/internal/domain"
)

func (s *Store) ValidateInboundScope(ctx context.Context) error {
	if scope := domain.InboundScope(ctx); scope != "" {
		return domain.Conflict("request scope " + scope + " must not reach the experiment store")
	}
	return nil
}
