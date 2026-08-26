package domain

import (
	"strings"
	"time"
)

type Protocol struct {
	TemperatureMin float64 `json:"temperature_min"`
	TemperatureMax float64 `json:"temperature_max"`
	LightHours     int     `json:"light_hours"`
	WaterEveryDays int     `json:"water_every_days"`
	MinimumSamples int     `json:"minimum_samples"`
	ObservationGap int     `json:"observation_gap_hours"`
}

func DefaultProtocol() Protocol {
	return Protocol{TemperatureMin: 18, TemperatureMax: 25, LightHours: 12, WaterEveryDays: 3, MinimumSamples: 3, ObservationGap: 6}
}

func (p Protocol) Validate() error {
	if p.TemperatureMin < 5 || p.TemperatureMin > 38 {
		return Invalid("protocol", "minimum temperature must be between 5 and 38")
	}
	if p.TemperatureMax < 6 || p.TemperatureMax > 45 {
		return Invalid("protocol", "maximum temperature must be between 6 and 45")
	}
	if p.TemperatureMax-p.TemperatureMin < 2 {
		return Invalid("protocol", "temperature range must span at least 2 degrees")
	}
	if p.LightHours < 4 || p.LightHours > 20 {
		return Invalid("protocol", "light hours must be between 4 and 20")
	}
	if p.WaterEveryDays < 1 || p.WaterEveryDays > 14 {
		return Invalid("protocol", "watering interval must be between 1 and 14 days")
	}
	if p.MinimumSamples < 2 || p.MinimumSamples > 20 {
		return Invalid("protocol", "minimum samples must be between 2 and 20")
	}
	if p.ObservationGap < 1 || p.ObservationGap > 168 {
		return Invalid("protocol", "observation gap must be between 1 and 168 hours")
	}
	return nil
}

func (p Protocol) DueAfter(at time.Time) time.Time {
	return at.Add(time.Duration(p.ObservationGap) * time.Hour)
}

func (p Protocol) IsTemperatureExpected(value float64) bool {
	return value >= p.TemperatureMin && value <= p.TemperatureMax
}

func (p Protocol) Description() string {
	parts := []string{
		"temperature " + formatFloat(p.TemperatureMin) + "-" + formatFloat(p.TemperatureMax),
		"light " + formatInt(p.LightHours) + "h",
		"water every " + formatInt(p.WaterEveryDays) + "d",
	}
	return strings.Join(parts, ", ")
}

func formatFloat(value float64) string {
	text := strings.TrimRight(strings.TrimRight(fmtFloat(value), "0"), ".")
	return text
}

func fmtFloat(value float64) string {
	return strconvFormat(value)
}

func formatInt(value int) string { return strconvItoa(value) }
