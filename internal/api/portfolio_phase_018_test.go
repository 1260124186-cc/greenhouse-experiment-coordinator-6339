package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
)

func TestPortfolioPhaseReturnsAggregate(t *testing.T) {
	h := New(service.New(store.New(), service.SystemClock{})).Handler()
	req := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewBufferString(`{"name":"Portfolio phase study","plant":"basil","culture_batches":["P1","P2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":2,"observation_gap_hours":6}}`))
	req.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	h.ServeHTTP(created, req)
	if created.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", created.Code, created.Body.String())
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/reports/portfolio", nil))
	if out.Code != http.StatusOK {
		t.Fatalf("portfolio=%d body=%s", out.Code, out.Body.String())
	}
}
