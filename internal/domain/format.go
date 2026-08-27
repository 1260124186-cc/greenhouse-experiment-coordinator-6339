package domain

import (
	"context"
	"strconv"
)

type closedExportPhaseKey struct{}

func WithClosedExportPhase(ctx context.Context) context.Context {
	return context.WithValue(ctx, closedExportPhaseKey{}, "closed-export")
}
func ClosedExportPhase(ctx context.Context) string {
	value, _ := ctx.Value(closedExportPhaseKey{}).(string)
	return value
}

func strconvFormat(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}

func strconvItoa(value int) string {
	return strconv.Itoa(value)
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func round(value float64) float64 {
	return float64(int(value*100+0.5)) / 100
}

func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var total float64
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func min(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	value := values[0]
	for _, candidate := range values[1:] {
		if candidate < value {
			value = candidate
		}
	}
	return value
}

func max(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	value := values[0]
	for _, candidate := range values[1:] {
		if candidate > value {
			value = candidate
		}
	}
	return value
}
