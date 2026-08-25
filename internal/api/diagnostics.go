package api

import "net/http"

func (s *Server) diagnostics(writer http.ResponseWriter, request *http.Request) {
	id := s.pathID(request)
	batch := request.URL.Query().Get("batch")
	diagnostics, err := s.service.Diagnostics(request.Context(), id, batch)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"diagnostics": diagnostics, "experiment_id": id})
}
