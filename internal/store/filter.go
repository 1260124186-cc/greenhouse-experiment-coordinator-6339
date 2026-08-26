package store

import (
	"sort"
	"strings"

	"greenhouse-experiment-coordinator/internal/domain"
)

type Filter struct {
	State *domain.State
	Plant string
	Limit int
}

func (f Filter) Matches(experiment domain.Experiment) bool {
	if f.State != nil && experiment.State != *f.State {
		return false
	}
	if f.Plant != "" && !strings.Contains(strings.ToLower(experiment.Plant), strings.ToLower(strings.TrimSpace(f.Plant))) {
		return false
	}
	return true
}

func sortExperiments(items []domain.Experiment) []domain.Experiment {
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	return items
}

func ApplyLimit(items []domain.Experiment, limit int) []domain.Experiment {
	if limit <= 0 || limit >= len(items) {
		return items
	}
	return append([]domain.Experiment(nil), items[:limit]...)
}

func NormalizeLimit(value int) int {
	if value <= 0 {
		return 50
	}
	if value > 200 {
		return 200
	}
	return value
}
