package domain

import (
	"strings"
	"time"
)

type Experiment struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Plant          string     `json:"plant"`
	CultureBatches []string   `json:"culture_batches"`
	Protocol       Protocol   `json:"protocol"`
	State          State      `json:"state"`
	CreatedAt      time.Time  `json:"created_at"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	ClosedAt       *time.Time `json:"closed_at,omitempty"`
	Revision       int        `json:"revision"`
}

type CreateExperiment struct {
	Name           string   `json:"name"`
	Plant          string   `json:"plant"`
	CultureBatches []string `json:"culture_batches"`
	Protocol       Protocol `json:"protocol"`
}

func (input CreateExperiment) Validate() error {
	if len(strings.TrimSpace(input.Name)) < 4 || len(strings.TrimSpace(input.Name)) > 120 {
		return Invalid("name", "name must be between 4 and 120 characters")
	}
	if len(strings.TrimSpace(input.Plant)) < 2 || len(strings.TrimSpace(input.Plant)) > 80 {
		return Invalid("plant", "plant must be between 2 and 80 characters")
	}
	if len(input.CultureBatches) < 2 || len(input.CultureBatches) > 12 {
		return Invalid("culture_batches", "provide between 2 and 12 culture batches")
	}
	seen := map[string]bool{}
	for _, batch := range input.CultureBatches {
		value := strings.TrimSpace(batch)
		if len(value) < 2 {
			return Invalid("culture_batches", "each culture batch needs at least 2 characters")
		}
		key := strings.ToLower(value)
		if seen[key] {
			return Invalid("culture_batches", "culture batches must be unique")
		}
		seen[key] = true
	}
	return input.Protocol.Validate()
}

func NewExperiment(id string, input CreateExperiment, now time.Time) Experiment {
	batches := make([]string, 0, len(input.CultureBatches))
	for _, batch := range input.CultureBatches {
		batches = append(batches, strings.TrimSpace(batch))
	}
	return Experiment{ID: id, Name: strings.TrimSpace(input.Name), Plant: strings.TrimSpace(input.Plant), CultureBatches: batches, Protocol: input.Protocol, State: Draft, CreatedAt: now, Revision: 1}
}

func (e *Experiment) Start(now time.Time) error {
	next, err := Transition(e.State, "start")
	if err != nil {
		return err
	}
	e.State = next
	e.StartedAt = &now
	e.Revision++
	return nil
}

func (e *Experiment) MoveToReview() error {
	next, err := Transition(e.State, "review")
	if err != nil {
		return err
	}
	e.State = next
	e.Revision++
	return nil
}

func (e *Experiment) Close(now time.Time) error {
	next, err := Transition(e.State, "close")
	if err != nil {
		return err
	}
	e.State = next
	e.ClosedAt = &now
	e.Revision++
	return nil
}

func (e Experiment) HasBatch(value string) bool {
	for _, batch := range e.CultureBatches {
		if strings.EqualFold(batch, strings.TrimSpace(value)) {
			return true
		}
	}
	return false
}

func (e Experiment) Age(at time.Time) time.Duration {
	if e.StartedAt == nil {
		return 0
	}
	return at.Sub(*e.StartedAt)
}
