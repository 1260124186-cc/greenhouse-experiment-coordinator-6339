package domain

import "context"

type alertPhaseKey struct{}

// WithAlertPhase carries the acknowledgement workflow phase across its write boundaries.
func WithAlertPhase(ctx context.Context, phase string) context.Context {
	return context.WithValue(ctx, alertPhaseKey{}, phase)
}

func AlertPhase(ctx context.Context) string {
	value, _ := ctx.Value(alertPhaseKey{}).(string)
	return value
}
