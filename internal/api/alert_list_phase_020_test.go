package api

import (
	"bytes"
	"encoding/json"
	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAlertListPhaseReturnsAlerts(t *testing.T) {
	h := New(service.New(store.New(), service.SystemClock{})).Handler()
	post := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
		r.Header.Set("Content-Type", "application/json")
		o := httptest.NewRecorder()
		h.ServeHTTP(o, r)
		return o
	}
	c := post("/experiments", `{"name":"Alert list phase study","plant":"basil","culture_batches":["L1","L2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":2,"observation_gap_hours":6}}`)
	var p struct {
		Experiment struct {
			ID string `json:"id"`
		} `json:"experiment"`
	}
	if e := json.Unmarshal(c.Body.Bytes(), &p); e != nil {
		t.Fatal(e)
	}
	if o := post("/experiments/"+p.Experiment.ID+"/start", "{}"); o.Code != http.StatusOK {
		t.Fatal(o.Code)
	}
	if o := post("/experiments/"+p.Experiment.ID+"/observations", `{"technician":"Ari","observed_at":"`+time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)+`","height_cm":10,"leaf_count":4,"health_score":40,"temperature":21}`); o.Code != http.StatusCreated {
		t.Fatal(o.Code, o.Body.String())
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/experiments/"+p.Experiment.ID+"/alerts", nil))
	if out.Code != http.StatusOK {
		t.Fatalf("alerts=%d body=%s", out.Code, out.Body.String())
	}
}
