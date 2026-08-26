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

func TestAlertAcknowledgementCompletesWorkflow(t *testing.T) {
	server := New(service.New(store.New(), service.SystemClock{})).Handler()
	created := postAlertJSON(t, server, "/experiments", `{"name":"Basil acknowledgement study","plant":"basil","culture_batches":["B1","B2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":3,"observation_gap_hours":6}}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", created.Code, created.Body.String())
	}
	var experiment struct {
		Experiment struct {
			ID string `json:"id"`
		} `json:"experiment"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &experiment); err != nil {
		t.Fatal(err)
	}
	started := postAlertJSON(t, server, "/experiments/"+experiment.Experiment.ID+"/start", "{}")
	if started.Code != http.StatusOK {
		t.Fatalf("start=%d body=%s", started.Code, started.Body.String())
	}
	observation := postAlertJSON(t, server, "/experiments/"+experiment.Experiment.ID+"/observations", `{"technician":"Ari","observed_at":"`+time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)+`","height_cm":12.4,"leaf_count":8,"health_score":40,"temperature":21.5,"notes":"leaf edges are dry"}`)
	if observation.Code != http.StatusCreated {
		t.Fatalf("observation=%d body=%s", observation.Code, observation.Body.String())
	}
	var observed struct {
		Alerts []struct {
			ID string `json:"id"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(observation.Body.Bytes(), &observed); err != nil {
		t.Fatal(err)
	}
	if len(observed.Alerts) == 0 {
		t.Fatal("expected a risk alert")
	}
	acknowledged := postAlertJSON(t, server, "/alerts/"+observed.Alerts[0].ID+"/acknowledge", `{"technician":"Mina"}`)
	if acknowledged.Code != http.StatusOK {
		t.Fatalf("acknowledge=%d body=%s", acknowledged.Code, acknowledged.Body.String())
	}
	var result struct {
		Acknowledged bool `json:"acknowledged"`
		Alert        struct {
			Acknowledged bool   `json:"acknowledged"`
			By           string `json:"acknowledged_by"`
		} `json:"alert"`
	}
	if err := json.Unmarshal(acknowledged.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.Acknowledged || !result.Alert.Acknowledged || result.Alert.By != "Mina" {
		t.Fatalf("acknowledgement=%+v", result)
	}
}

func postAlertJSON(t *testing.T, handler http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
