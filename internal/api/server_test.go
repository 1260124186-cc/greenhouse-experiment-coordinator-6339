package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
)

func TestHealthAndCreateExperiment(t *testing.T) {
	server := New(service.New(store.New(), service.SystemClock{})).Handler()
	health := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthResponse := httptest.NewRecorder()
	server.ServeHTTP(healthResponse, health)
	if healthResponse.Code != http.StatusOK {
		t.Fatalf("health=%d", healthResponse.Code)
	}
	body := []byte(`{"name":"Basil study","plant":"basil","culture_batches":["A1","A2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":3,"observation_gap_hours":6}}`)
	request := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewReader(body))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", response.Code, response.Body.String())
	}
}
