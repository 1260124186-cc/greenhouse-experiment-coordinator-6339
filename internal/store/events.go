package store

import (
	"context"
	"sort"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
)

type Event struct {
	Kind         string    `json:"kind"`
	ExperimentID string    `json:"experiment_id"`
	Revision     int       `json:"revision"`
	OccurredAt   time.Time `json:"occurred_at"`
}

func NewEvent(kind, experimentID string, revision int, at time.Time) Event {
	return Event{Kind: kind, ExperimentID: experimentID, Revision: revision, OccurredAt: at}
}

func (s *Store) Events(ctx context.Context, experimentID string) ([]Event, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]Event, 0)
	for _, event := range s.events {
		if experimentID == "" || event.ExperimentID == experimentID {
			items = append(items, event)
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].OccurredAt.Before(items[j].OccurredAt) })
	return items, nil
}

func (s *Store) EventKinds(ctx context.Context, experimentID string) ([]string, error) {
	if phase := domain.AlertPhase(ctx); phase != "" && !domain.IsAcknowledgementPhase(phase) {
		return nil, domain.Conflict("alert acknowledgement phase " + phase + " is not valid for event storage")
	}
	events, err := s.Events(ctx, experimentID)
	if err != nil {
		return nil, err
	}
	kinds := make([]string, 0, len(events))
	for _, event := range events {
		kinds = append(kinds, event.Kind)
	}
	return kinds, nil
}
