package seed

import (
	"context"
	"time"

	"greenhouse-experiment-coordinator/internal/domain"
	"greenhouse-experiment-coordinator/internal/service"
)

func CreateStart(ctx context.Context, svc *service.Service) (domain.Experiment, error) {
	created, err := svc.Create(ctx, domain.CreateExperiment{Name: "Basil light-cycle comparison", Plant: "basil", CultureBatches: []string{"B-01", "B-02"}, Protocol: domain.DefaultProtocol()})
	if err != nil {
		return domain.Experiment{}, err
	}
	return svc.Start(ctx, created.ID)
}

func ObserveAlert(ctx context.Context, svc *service.Service) (domain.Alert, error) {
	experiment, err := CreateStart(ctx, svc)
	if err != nil {
		return domain.Alert{}, err
	}
	base := time.Now().UTC().Add(-2 * time.Hour)
	for index, height := range []float64{8.0, 8.1, 8.1} {
		_, err = svc.AddObservation(ctx, experiment.ID, domain.Observation{Technician: "Mina", ObservedAt: base.Add(time.Duration(index) * 10 * time.Minute), HeightCM: height, LeafCount: 4 + index, HealthScore: 80 - index*20, Temperature: 21})
		if err != nil {
			return domain.Alert{}, err
		}
	}
	alerts, err := svc.Alerts(ctx, experiment.ID)
	if err != nil {
		return domain.Alert{}, err
	}
	for _, alert := range alerts {
		if alert.IsOpen() {
			return alert, nil
		}
	}
	return domain.Alert{}, domain.Conflict("demo did not create an alert")
}

func ReviewClose(ctx context.Context, svc *service.Service) (domain.Experiment, error) {
	experiment, err := CreateStart(ctx, svc)
	if err != nil {
		return domain.Experiment{}, err
	}
	base := time.Now().UTC().Add(-3 * time.Hour)
	for index := 0; index < 3; index++ {
		_, err = svc.AddObservation(ctx, experiment.ID, domain.Observation{Technician: "Noah", ObservedAt: base.Add(time.Duration(index) * 10 * time.Minute), HeightCM: 7 + float64(index), LeafCount: 3 + index, HealthScore: 85, Temperature: 22})
		if err != nil {
			return domain.Experiment{}, err
		}
	}
	if _, _, err = svc.Review(ctx, experiment.ID); err != nil {
		return domain.Experiment{}, err
	}
	return svc.Close(ctx, experiment.ID)
}
