package api

import (
	"net/http"
	"strings"

	"greenhouse-experiment-coordinator/internal/service"
)

type Server struct {
	service *service.Service
	mux     *http.ServeMux
}

func New(svc *service.Service) *Server {
	server := &Server{service: svc, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) Handler() http.Handler { return s.logging(s.mux) }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /experiments", s.listExperiments)
	s.mux.HandleFunc("POST /experiments", s.createExperiment)
	s.mux.HandleFunc("GET /experiments/{id}", s.getExperiment)
	s.mux.HandleFunc("POST /experiments/{id}/start", s.startExperiment)
	s.mux.HandleFunc("POST /experiments/{id}/observations", s.addObservation)
	s.mux.HandleFunc("GET /experiments/{id}/observations", s.listObservations)
	s.mux.HandleFunc("POST /experiments/{id}/review", s.reviewExperiment)
	s.mux.HandleFunc("POST /experiments/{id}/close", s.closeExperiment)
	s.mux.HandleFunc("GET /experiments/{id}/summary", s.summary)
	s.mux.HandleFunc("GET /experiments/{id}/report", s.experimentReport)
	s.mux.HandleFunc("GET /experiments/{id}/diagnostics", s.diagnostics)
	s.mux.HandleFunc("GET /exports/closed", s.exportClosed)
	s.mux.HandleFunc("GET /reports/portfolio", s.portfolioReport)
	s.mux.HandleFunc("GET /experiments/{id}/alerts", s.listAlerts)
	s.mux.HandleFunc("POST /alerts/{id}/acknowledge", s.acknowledgeAlert)
	s.mux.HandleFunc("GET /exports/experiments", s.exportExperiments)
	s.mux.HandleFunc("POST /demo/workflow/create-start", s.demoCreateStart)
	s.mux.HandleFunc("POST /demo/workflow/observe-alert", s.demoObserveAlert)
	s.mux.HandleFunc("POST /demo/workflow/review-close", s.demoReviewClose)
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.service.Health(request.Context()))
}
func (s *Server) pathID(request *http.Request) string {
	return strings.TrimSpace(request.PathValue("id"))
}
