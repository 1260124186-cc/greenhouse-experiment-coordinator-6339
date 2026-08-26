package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
)

func TestObservationRequestPhasePersistsObservationAndAlert(t *testing.T) {
	server := New(service.New(store.New(), service.SystemClock{})).Handler()
	created := postJSON(t, server, "/experiments", `{"name":"Basil phase study","plant":"basil","culture_batches":["B1","B2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":3,"observation_gap_hours":6}}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", created.Code, created.Body.String())
	}
	var createPayload struct { Experiment struct { ID string `json:"id"` } `json:"experiment"` }
	if err := json.Unmarshal(created.Body.Bytes(), &createPayload); err != nil { t.Fatal(err) }
	started := postJSON(t, server, "/experiments/"+createPayload.Experiment.ID+"/start", "{}")
	if started.Code != http.StatusOK { t.Fatalf("start=%d body=%s", started.Code, started.Body.String()) }
	observedAt := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)
	observation := postJSON(t, server, "/experiments/"+createPayload.Experiment.ID+"/observations", `{"technician":"Ari","observed_at":"`+observedAt+`","height_cm":12.4,"leaf_count":8,"health_score":40,"temperature":21.5,"notes":"leaf edges are dry"}`)
	if observation.Code != http.StatusCreated { t.Fatalf("observation=%d body=%s", observation.Code, observation.Body.String()) }
	var result struct { Alerts []struct { Code string `json:"code"` } `json:"alerts"` }
	if err := json.Unmarshal(observation.Body.Bytes(), &result); err != nil { t.Fatal(err) }
	if len(result.Alerts) == 0 || result.Alerts[0].Code != "health_drop" { t.Fatalf("alerts=%+v", result.Alerts) }
}

func postJSON(t *testing.T, handler http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
