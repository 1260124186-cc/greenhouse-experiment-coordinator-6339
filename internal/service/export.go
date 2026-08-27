package service

import (
	"context"
	"sort"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

type ExportRow struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Plant        string       `json:"plant"`
	State        domain.State `json:"state"`
	Observations int          `json:"observations"`
	HealthBand   string       `json:"health_band"`
	Readiness    string       `json:"readiness"`
	ExportedAt   time.Time    `json:"exported_at"`
}

func (s *Service) Export(ctx context.Context, filter store.Filter) ([]ExportRow, error) {
	items, err := s.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	rows := make([]ExportRow, 0, len(items))
	for _, item := range items {
		summary, err := s.Summary(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ExportRow{ID: item.ID, Name: item.Name, Plant: item.Plant, State: item.State, Observations: summary.ObservationCount, HealthBand: HealthBand(summary.AverageHealth), Readiness: summary.Readiness, ExportedAt: s.clock.Now()})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return rows, nil
}

func (s *Service) ClosedExport(ctx context.Context) ([]ExportRow, error) {
	if domain.ClosedExportPhase(ctx) != "" {
		return nil, domain.Conflict("closed export phase cannot enter export service")
	}
	ctx = domain.WithClosedExportPhase(ctx)
	state := domain.Closed
	return s.Export(ctx, store.Filter{State: &state, Limit: 200})
}
