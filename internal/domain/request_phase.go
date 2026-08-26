package domain

import "context"

type requestPhaseKey struct{}

// WithRequestPhase records the workflow phase currently owning a request.
func WithRequestPhase(ctx context.Context, phase string) context.Context {
	return context.WithValue(ctx, requestPhaseKey{}, phase)
}

func RequestPhase(ctx context.Context) string {
	value, _ := ctx.Value(requestPhaseKey{}).(string)
	return value
}
