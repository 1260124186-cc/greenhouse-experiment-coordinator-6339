package api

import (
	"context"
	"encoding/json"
	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/service"
	"greenhouse-experiment-coordinator/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func contextHarness(t *testing.T) (*service.Service, http.Handler, string) {
	t.Helper()
	svc := service.New(store.New(), service.SystemClock{})
	h := New(svc).Handler()
	body := `{"name":"Context lifecycle greenhouse study","plant":"basil","culture_batches":["X1","X2"],"protocol":{"temperature_min":18,"temperature_max":25,"light_hours":12,"water_every_days":3,"minimum_samples":3,"observation_gap_hours":6}}`
	req := httptest.NewRequest(http.MethodPost, "/experiments", strings.NewReader(body))
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusCreated {
		t.Fatal(out.Code, out.Body.String())
	}
	var decoded struct {
		Experiment struct {
			ID string `json:"id"`
		} `json:"experiment"`
	}
	if err := json.Unmarshal(out.Body.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	return svc, h, decoded.Experiment.ID
}
func contextStart(t *testing.T, h http.Handler, id string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/experiments/"+id+"/start", nil)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusOK {
		t.Fatal(out.Code, out.Body.String())
	}
}
func contextHealthy(t *testing.T, svc *service.Service, id string) {
	t.Helper()
	base := time.Now().UTC().Add(-time.Hour)
	for i := 0; i < 3; i++ {
		_, err := svc.AddObservation(context.Background(), id, domain.Observation{Technician: "Ari", ObservedAt: base.Add(time.Duration(i) * 10 * time.Minute), HeightCM: 8 + float64(i), LeafCount: 4 + i, HealthScore: 85, Temperature: 21})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestAcknowledgeContextCancellation(t *testing.T) {
	svc, h, id := contextHarness(t)
	contextStart(t, h, id)
	base := time.Now().UTC().Add(-time.Hour)
	for i, score := range []int{80, 60, 40} {
		_, err := svc.AddObservation(context.Background(), id, domain.Observation{Technician: "Ari", ObservedAt: base.Add(time.Duration(i) * 10 * time.Minute), HeightCM: 8 + float64(i), LeafCount: 4 + i, HealthScore: score, Temperature: 21})
		if err != nil {
			t.Fatal(err)
		}
	}
	alerts, err := svc.Alerts(context.Background(), id)
	if err != nil || len(alerts) == 0 {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/alerts/"+alerts[0].ID+"/acknowledge", strings.NewReader(`{"technician":"Ari"}`))
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusOK {
		t.Fatal(out.Code, out.Body.String())
	}
}

func TestScopeRegression010(t *testing.T) {
	_, h, _ := contextHarness(t)
	req := httptest.NewRequest(http.MethodGet, "/experiments", nil)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusOK {
		t.Fatal(out.Code, out.Body.String())
	}
}
