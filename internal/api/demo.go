package api

import (
	"net/http"

	"greenhouse-experiment-coordinator/internal/seed"
)

func (s *Server) demoCreateStart(writer http.ResponseWriter, request *http.Request) {
	experiment, err := seed.CreateStart(request.Context(), s.service)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiment": experiment, "state": experiment.State})
}

func (s *Server) demoObserveAlert(writer http.ResponseWriter, request *http.Request) {
	alert, err := seed.ObserveAlert(request.Context(), s.service)
	if err != nil {
		writeError(writer, err)
		return
	}
	alert, err = s.service.AcknowledgeAlert(request.Context(), alert.ID, "Mina")
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"alert": alert, "acknowledged": alert.Acknowledged})
}

func (s *Server) demoReviewClose(writer http.ResponseWriter, request *http.Request) {
	experiment, err := seed.ReviewClose(request.Context(), s.service)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"experiment": experiment, "state": experiment.State})
}
