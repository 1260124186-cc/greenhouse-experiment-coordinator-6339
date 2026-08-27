package api

import (
	"net/http"
	"strings"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

func (s *Server) exportExperiments(writer http.ResponseWriter, request *http.Request) {
	filter := store.Filter{Plant: strings.TrimSpace(request.URL.Query().Get("plant")), Limit: 200}
	if raw := strings.TrimSpace(request.URL.Query().Get("state")); raw != "" {
		state, err := domain.ParseState(raw)
		if err != nil {
			writeError(writer, err)
			return
		}
		filter.State = &state
	}
	rows, err := s.service.Export(request.Context(), filter)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiments": rows, "count": len(rows)})
}

func (s *Server) exportClosed(writer http.ResponseWriter, request *http.Request) {
	request = request.WithContext(domain.WithClosedExportPhase(request.Context()))
	rows, err := s.service.ClosedExport(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiments": rows, "count": len(rows)})
}
