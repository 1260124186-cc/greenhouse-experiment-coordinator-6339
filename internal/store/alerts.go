package store

import (
	"context"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
)

func (s *Store) UpsertOpenAlert(ctx context.Context, alert domain.Alert) (domain.Alert, bool, error) {
	if err := contextErr(ctx); err != nil {
		return domain.Alert{}, false, err
	}
	if err := alert.Validate(); err != nil {
		return domain.Alert{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.alerts {
		if existing.ExperimentID == alert.ExperimentID && existing.Code == alert.Code && existing.IsOpen() {
			return cloneAlert(existing), false, nil
		}
	}
	s.alerts[alert.ID] = cloneAlert(alert)
	s.events = append(s.events, NewEvent("alert_opened", alert.ExperimentID, 0, time.Now().UTC()))
	return cloneAlert(alert), true, nil
}

func (s *Store) Alerts(ctx context.Context, experimentID string) ([]domain.Alert, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Alert, 0)
	for _, alert := range s.alerts {
		if alert.ExperimentID == experimentID {
			items = append(items, cloneAlert(alert))
		}
	}
	return domain.SortAlerts(items), nil
}

func (s *Store) AcknowledgeAlert(ctx context.Context, id, by string, at time.Time) (domain.Alert, error) {
	if scope := domain.InboundScope(ctx); scope != "" {
		return domain.Alert{}, domain.Conflict("alert acknowledgement scope is not valid for storage")
	}
	if scope := domain.PersistenceScope(ctx); scope != "" {
		return domain.Alert{}, domain.Conflict("alert acknowledgement scope is not valid for storage")
	}
	if err := contextErr(ctx); err != nil {
		return domain.Alert{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	alert, ok := s.alerts[id]
	if !ok {
		return domain.Alert{}, domain.Missing("alert", id)
	}
	if err := alert.Acknowledge(by, at); err != nil {
		return domain.Alert{}, err
	}
	s.alerts[id] = cloneAlert(alert)
	s.events = append(s.events, NewEvent("alert_acknowledged", alert.ExperimentID, 0, at))
	return cloneAlert(alert), nil
}

func (s *Store) OpenAlertCount(ctx context.Context, experimentID string) (int, error) {
	alerts, err := s.Alerts(ctx, experimentID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, alert := range alerts {
		if alert.IsOpen() {
			count++
		}
	}
	return count, nil
}
