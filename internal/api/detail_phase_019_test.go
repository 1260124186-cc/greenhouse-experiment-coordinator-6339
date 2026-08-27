package api

import (
	"bytes"
	"encoding/json"
	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDetailPhaseReturnsExperiment(t *testing.T) {
	h := New(service.New(store.New(), service.SystemClock{})).Handler()
	req := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewBufferString(`{"name":"Detail phase study","plant":"basil","culture_batches":["D1","D2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":2,"observation_gap_hours":6}}`))
	req.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	h.ServeHTTP(created, req)
	var p struct {
		Experiment struct {
			ID string `json:"id"`
		} `json:"experiment"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/experiments/"+p.Experiment.ID, nil))
	if out.Code != http.StatusOK {
		t.Fatalf("detail=%d body=%s", out.Code, out.Body.String())
	}
}
