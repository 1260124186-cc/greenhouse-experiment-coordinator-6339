package service

import (
	"context"
	"sort"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

type PortfolioReport struct {
	TotalExperiments int                       `json:"total_experiments"`
	ByState          map[domain.State]int      `json:"by_state"`
	Reports          []domain.ExperimentReport `json:"reports"`
	OpenAlerts       int                       `json:"open_alerts"`
	CoveragePercent  float64                   `json:"coverage_percent"`
}

func (s *Service) Report(ctx context.Context, id string) (domain.ExperimentReport, error) {
	experiment, err := s.store.Get(ctx, id)
	if err != nil {
		return domain.ExperimentReport{}, err
	}
	observations, err := s.store.Observations(ctx, id)
	if err != nil {
		return domain.ExperimentReport{}, err
	}
	alerts, err := s.store.Alerts(ctx, id)
	if err != nil {
		return domain.ExperimentReport{}, err
	}
	return domain.BuildReport(experiment, observations, alerts, s.clock.Now()), nil
}

func (s *Service) Portfolio(ctx context.Context, filter store.Filter) (PortfolioReport, error) {
	if domain.PortfolioPhase(ctx) != "" {
		return PortfolioReport{}, domain.Conflict("portfolio phase cannot enter report service")
	}
	ctx = domain.WithPortfolioPhase(ctx)
	experiments, err := s.List(ctx, filter)
	if err != nil {
		return PortfolioReport{}, err
	}
	report := PortfolioReport{TotalExperiments: len(experiments), ByState: map[domain.State]int{}, Reports: make([]domain.ExperimentReport, 0, len(experiments))}
	coverages := make([]float64, 0, len(experiments))
	for _, experiment := range experiments {
		detail, err := s.Report(ctx, experiment.ID)
		if err != nil {
			return PortfolioReport{}, err
		}
		report.ByState[experiment.State]++
		report.OpenAlerts += detail.Summary.OpenAlertCount
		coverages = append(coverages, domain.WindowCoverage(detail.Windows))
		report.Reports = append(report.Reports, detail)
	}
	report.CoveragePercent = coverageMedian(coverages)
	sort.SliceStable(report.Reports, func(left, right int) bool {
		return report.Reports[left].Name < report.Reports[right].Name
	})
	return report, nil
}

func (s *Service) ExperimentReadiness(ctx context.Context, id string) (string, error) {
	report, err := s.Report(ctx, id)
	if err != nil {
		return "", err
	}
	return report.Summary.Readiness, nil
}

func (s *Service) NeedsObservation(ctx context.Context, id string) (bool, error) {
	report, err := s.Report(ctx, id)
	if err != nil {
		return false, err
	}
	for _, window := range report.Windows {
		if window.Overdue {
			return true, nil
		}
	}
	return report.Summary.Readiness == "needs_more_observations", nil
}

func coverageMedian(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sort.Float64s(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return (values[middle-1] + values[middle]) / 2
}
