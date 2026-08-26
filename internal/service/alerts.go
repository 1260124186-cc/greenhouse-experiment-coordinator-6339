package service

import (
	"context"
	"strings"

	"greenhouse-experiment-coordinator/internal/domain"
)

func (s *Service) Alerts(ctx context.Context, experimentID string) ([]domain.Alert, error) {
	return s.store.Alerts(ctx, experimentID)
}

func (s *Service) AcknowledgeAlert(ctx context.Context, id, technician string) (domain.Alert, error) {
	if err := s.store.ValidateInboundScope(ctx); err != nil {
		return domain.Alert{}, err
	}
	ctx = domain.WithPersistenceScope(ctx, "alert-persist")
	if strings.TrimSpace(technician) == "" {
		return domain.Alert{}, domain.Invalid("technician", "technician is required")
	}
	return s.store.AcknowledgeAlert(ctx, id, strings.TrimSpace(technician), s.clock.Now())
}

func (s *Service) HasCriticalAlert(ctx context.Context, experimentID string) (bool, error) {
	alerts, err := s.store.Alerts(ctx, experimentID)
	if err != nil {
		return false, err
	}
	for _, alert := range alerts {
		if alert.IsOpen() && alert.Severity == "critical" {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) AlertCodes(ctx context.Context, experimentID string) ([]string, error) {
	alerts, err := s.store.Alerts(ctx, experimentID)
	if err != nil {
		return nil, err
	}
	codes := make([]string, 0, len(alerts))
	for _, alert := range alerts {
		codes = append(codes, alert.Code)
	}
	return codes, nil
}
