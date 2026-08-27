package domain

import (
	"strings"
	"time"
)

type Alert struct {
	ID             string     `json:"id"`
	ExperimentID   string     `json:"experiment_id"`
	Code           string     `json:"code"`
	Severity       string     `json:"severity"`
	Message        string     `json:"message"`
	CreatedAt      time.Time  `json:"created_at"`
	Acknowledged   bool       `json:"acknowledged"`
	AcknowledgedBy string     `json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
}

func (a Alert) Validate() error {
	if strings.TrimSpace(a.ExperimentID) == "" {
		return Invalid("alert", "experiment id is required")
	}
	if strings.TrimSpace(a.Code) == "" {
		return Invalid("alert", "code is required")
	}
	if strings.TrimSpace(a.Message) == "" {
		return Invalid("alert", "message is required")
	}
	switch a.Severity {
	case "info", "warning", "critical":
	default:
		return Invalid("alert", "severity must be info, warning, or critical")
	}
	return nil
}

func (a Alert) IsOpen() bool { return !a.Acknowledged }

func (a *Alert) Acknowledge(by string, at time.Time) error {
	if strings.TrimSpace(by) == "" {
		return Invalid("acknowledged_by", "acknowledging technician is required")
	}
	if a.Acknowledged {
		return Conflict("alert has already been acknowledged")
	}
	a.Acknowledged = true
	a.AcknowledgedBy = strings.TrimSpace(by)
	a.AcknowledgedAt = &at
	return nil
}

func AlertPriority(severity string) int {
	switch severity {
	case "critical":
		return 3
	case "warning":
		return 2
	case "info":
		return 1
	default:
		return 0
	}
}

func SortAlerts(items []Alert) []Alert {
	out := append([]Alert(nil), items...)
	for left := 0; left < len(out); left++ {
		for right := left + 1; right < len(out); right++ {
			if AlertPriority(out[right].Severity) > AlertPriority(out[left].Severity) || (out[right].Severity == out[left].Severity && out[right].CreatedAt.Before(out[left].CreatedAt)) {
				out[left], out[right] = out[right], out[left]
			}
		}
	}
	return out
}
