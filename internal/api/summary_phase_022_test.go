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

func TestSummaryPhaseReturnsExperimentSummary(t *testing.T) {
	h := New(service.New(store.New(), service.SystemClock{})).Handler()
	r := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewBufferString(`{"name":"Summary phase study","plant":"basil","culture_batches":["S1","S2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":2,"observation_gap_hours":6}}`))
	r.Header.Set("Content-Type", "application/json")
	o := httptest.NewRecorder()
	h.ServeHTTP(o, r)
	var p struct {
		Experiment struct {
			ID string `json:"id"`
		} `json:"experiment"`
	}
	if e := json.Unmarshal(o.Body.Bytes(), &p); e != nil {
		t.Fatal(e)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/experiments/"+p.Experiment.ID+"/summary", nil))
	if out.Code != http.StatusOK {
		t.Fatalf("summary=%d body=%s", out.Code, out.Body.String())
	}
}
