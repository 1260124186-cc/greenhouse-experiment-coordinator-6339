package domain

import "context"

type alertPhaseKey struct{}

// AcknowledgementPhaseAPI marks the context while the acknowledgement request
// is being handled by the API layer.
const AcknowledgementPhaseAPI = "alert-acknowledgement-api"

// AcknowledgementPhaseStore marks the context while the acknowledgement is
// being persisted by the store layer. Storage boundaries must accept requests
// that carry either acknowledgement phase, since the phase is propagated from
// the API entry point through to persistence.
const AcknowledgementPhaseStore = "alert-acknowledgement-store"

// WithAlertPhase carries the acknowledgement workflow phase across its write boundaries.
func WithAlertPhase(ctx context.Context, phase string) context.Context {
	return context.WithValue(ctx, alertPhaseKey{}, phase)
}

func AlertPhase(ctx context.Context) string {
	value, _ := ctx.Value(alertPhaseKey{}).(string)
	return value
}

// IsAcknowledgementPhase reports whether phase identifies a valid alert
// acknowledgement workflow stage that storage boundaries are permitted to
// persist within. Empty phases are accepted so non-acknowledgement callers
// retain read access to shared storage helpers.
func IsAcknowledgementPhase(phase string) bool {
	switch phase {
	case "", AcknowledgementPhaseAPI, AcknowledgementPhaseStore:
		return true
	default:
		return false
	}
}
