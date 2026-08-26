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
	if strings.TrimSpace(technician) == "" {
		return domain.Alert{}, domain.Invalid("technician", "technician is required")
	}
	ctx = domain.WithAlertPhase(ctx, domain.AcknowledgementPhaseStore)
	alert, err := s.store.AcknowledgeAlert(ctx, id, strings.TrimSpace(technician), s.clock.Now())
	if err != nil {
		return domain.Alert{}, err
	}
	if _, err := s.store.EventKinds(ctx, alert.ExperimentID); err != nil {
		return domain.Alert{}, err
	}
	return alert, nil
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
