package service

import (
	"context"
	"testing"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/store"
)

type fixedClock struct{ value time.Time }

func (c fixedClock) Now() time.Time { return c.value }

func newTestService() *Service {
	return New(store.New(), fixedClock{value: time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)})
}

func createRunning(t *testing.T, svc *Service) domain.Experiment {
	t.Helper()
	created, err := svc.Create(context.Background(), domain.CreateExperiment{Name: "Tomato growth study", Plant: "tomato", CultureBatches: []string{"T1", "T2"}, Protocol: domain.DefaultProtocol()})
	if err != nil {
		t.Fatal(err)
	}
	running, err := svc.Start(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	return running
}

func TestObservationCreatesAlertAndBlocksClose(t *testing.T) {
	svc := newTestService()
	running := createRunning(t, svc)
	base := time.Date(2026, 8, 25, 7, 0, 0, 0, time.UTC)
	for i, score := range []int{80, 60, 40} {
		_, err := svc.AddObservation(context.Background(), running.ID, domain.Observation{Technician: "Ari", ObservedAt: base.Add(time.Duration(i) * 10 * time.Minute), HeightCM: 8 + float64(i)/10, LeafCount: 3 + i, HealthScore: score, Temperature: 21})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := svc.Review(context.Background(), running.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Close(context.Background(), running.ID); err == nil {
		t.Fatal("expected open alert to block close")
	}
}

func TestReviewAndCloseAfterAcknowledgement(t *testing.T) {
	svc := newTestService()
	running := createRunning(t, svc)
	base := time.Date(2026, 8, 25, 7, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		_, err := svc.AddObservation(context.Background(), running.ID, domain.Observation{Technician: "Ari", ObservedAt: base.Add(time.Duration(i) * 10 * time.Minute), HeightCM: 8 + float64(i), LeafCount: 3 + i, HealthScore: 85, Temperature: 21})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := svc.Review(context.Background(), running.ID); err != nil {
		t.Fatal(err)
	}
	closed, err := svc.Close(context.Background(), running.ID)
	if err != nil {
		t.Fatal(err)
	}
	if closed.State != domain.Closed {
		t.Fatalf("got %s", closed.State)
	}
}
