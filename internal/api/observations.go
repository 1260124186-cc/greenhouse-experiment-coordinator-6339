package api

import (
	"net/http"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
)

type observationInput struct {
	Technician  string  `json:"technician"`
	ObservedAt  string  `json:"observed_at"`
	HeightCM    float64 `json:"height_cm"`
	LeafCount   int     `json:"leaf_count"`
	HealthScore int     `json:"health_score"`
	Temperature float64 `json:"temperature"`
	Notes       string  `json:"notes"`
}

func (s *Server) addObservation(writer http.ResponseWriter, request *http.Request) {
	var input observationInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	observedAt, err := time.Parse(time.RFC3339, input.ObservedAt)
	if err != nil {
		writeError(writer, domain.Invalid("observed_at", "observed_at must be RFC3339"))
		return
	}
	result, err := s.service.AddObservation(request.Context(), s.pathID(request), domain.Observation{Technician: input.Technician, ObservedAt: observedAt, HeightCM: input.HeightCM, LeafCount: input.LeafCount, HealthScore: input.HealthScore, Temperature: input.Temperature, Notes: input.Notes})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, result)
}

func (s *Server) listObservations(writer http.ResponseWriter, request *http.Request) {
	items, err := s.service.Observations(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"observations": domain.SortObservations(items), "count": len(items)})
}

func (s *Server) listAlerts(writer http.ResponseWriter, request *http.Request) {
	items, err := s.service.Alerts(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"alerts": items, "count": len(items)})
}

func (s *Server) acknowledgeAlert(writer http.ResponseWriter, request *http.Request) {
	request = request.WithContext(domain.WithAlertPhase(request.Context(), domain.AcknowledgementPhaseAPI))
	var payload struct {
		Technician string `json:"technician"`
	}
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, err)
		return
	}
	alert, err := s.service.AcknowledgeAlert(request.Context(), s.pathID(request), payload.Technician)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"alert": alert, "acknowledged": alert.Acknowledged})
}
