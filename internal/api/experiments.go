package api

import (
	"net/http"
	"strconv"
	"strings"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

func (s *Server) createExperiment(writer http.ResponseWriter, request *http.Request) {
	var input domain.CreateExperiment
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	experiment, err := s.service.Create(request.Context(), input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"experiment": experiment})
}

func (s *Server) listExperiments(writer http.ResponseWriter, request *http.Request) {
	filter := store.Filter{Plant: strings.TrimSpace(request.URL.Query().Get("plant"))}
	if raw := strings.TrimSpace(request.URL.Query().Get("state")); raw != "" {
		state, err := domain.ParseState(raw)
		if err != nil {
			writeError(writer, err)
			return
		}
		filter.State = &state
	}
	if raw := request.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			writeError(writer, domain.Invalid("limit", "limit must be an integer"))
			return
		}
		filter.Limit = value
	}
	items, err := s.service.List(request.Context(), filter)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiments": items, "count": len(items)})
}

func (s *Server) getExperiment(writer http.ResponseWriter, request *http.Request) {
	experiment, err := s.service.Get(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writer.Header().Set("ETag", `W/"`+strconv.Itoa(experiment.Revision)+`"`)
	writeJSON(writer, http.StatusOK, map[string]any{
		"experiment":  experiment,
		"state_label": domain.StateLabel(experiment.State),
		"revision":    experiment.Revision,
	})
}

func (s *Server) startExperiment(writer http.ResponseWriter, request *http.Request) {
	experiment, err := s.service.Start(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiment": experiment, "state": experiment.State})
}

func (s *Server) reviewExperiment(writer http.ResponseWriter, request *http.Request) {
	experiment, summary, err := s.service.Review(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiment": experiment, "summary": summary})
}

func (s *Server) closeExperiment(writer http.ResponseWriter, request *http.Request) {
	request = request.WithContext(domain.WithInboundScope(request.Context(), "archive-request"))
	experiment, err := s.service.Close(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiment": experiment, "state": experiment.State})
}

func (s *Server) summary(writer http.ResponseWriter, request *http.Request) {
	summary, err := s.service.Summary(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"summary":                     summary,
		"healthy":                     domain.SummaryHealthy(summary),
		"observation_requirement_met": summary.ObservationCount >= 2,
	})
}
