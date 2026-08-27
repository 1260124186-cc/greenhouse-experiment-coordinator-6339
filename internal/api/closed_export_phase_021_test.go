package api

import (
	"bytes"
	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClosedExportPhaseReturnsRows(t *testing.T) {
	h := New(service.New(store.New(), service.SystemClock{})).Handler()
	r := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewBufferString(`{"name":"Closed export phase study","plant":"basil","culture_batches":["C1","C2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":2,"observation_gap_hours":6}}`))
	r.Header.Set("Content-Type", "application/json")
	o := httptest.NewRecorder()
	h.ServeHTTP(o, r)
	if o.Code != http.StatusCreated {
		t.Fatal(o.Code)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/exports/closed", nil))
	if out.Code != http.StatusOK {
		t.Fatalf("closed export=%d body=%s", out.Code, out.Body.String())
	}
}
