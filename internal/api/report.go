package api

import (
	"net/http"
	"strconv"
	"strings"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

func (s *Server) experimentReport(writer http.ResponseWriter, request *http.Request) {
	report, err := s.service.Report(request.Context(), s.pathID(request))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"report":                  report,
		"window_coverage_percent": domain.WindowCoverage(report.Windows),
		"open_alert_codes":        report.AlertCodes,
	})
}

func (s *Server) portfolioReport(writer http.ResponseWriter, request *http.Request) {
	request = request.WithContext(domain.WithPortfolioPhase(request.Context()))
	filter, err := reportFilter(request)
	if err != nil {
		writeError(writer, err)
		return
	}
	report, err := s.service.Portfolio(request.Context(), filter)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"portfolio": report})
}

func reportFilter(request *http.Request) (store.Filter, error) {
	filter := store.Filter{Plant: strings.TrimSpace(request.URL.Query().Get("plant"))}
	stateText := strings.TrimSpace(request.URL.Query().Get("state"))
	if stateText != "" {
		state, err := domain.ParseState(stateText)
		if err != nil {
			return store.Filter{}, err
		}
		filter.State = &state
	}
	if limitText := strings.TrimSpace(request.URL.Query().Get("limit")); limitText != "" {
		limit, err := strconv.Atoi(limitText)
		if err != nil {
			return store.Filter{}, domain.Invalid("limit", "limit must be an integer")
		}
		filter.Limit = limit
	}
	return filter, nil
}
