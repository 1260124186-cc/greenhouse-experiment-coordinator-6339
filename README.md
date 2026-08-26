# Greenhouse Experiment Coordinator

Greenhouse Experiment Coordinator is a Go HTTP service for research teams that coordinate plant-cultivation experiments. Experiment leads define protocols and start runs, greenhouse technicians submit observations and acknowledge risk alerts, and data reviewers inspect summaries or export archived experiment metadata.

## Structure

- `cmd/server`: HTTP server entry point.
- `internal/api`: JSON routing, request decoding, and HTTP error handling.
- `internal/domain`: experiment states, protocol rules, observations, alerts, and summaries.
- `internal/service`: lifecycle orchestration, trend analysis, alerting, review, and export behavior.
- `internal/store`: concurrency-safe in-memory persistence and event storage.
- `internal/seed`: deterministic demonstration workflows used for runtime verification.

## Run

```bash
PORT=8080 go run ./cmd/server
```

The server exposes `GET /healthz`, experiment lifecycle endpoints under `/experiments`, alert acknowledgement under `/alerts`, and `GET /exports/experiments`.

## Build and test

```bash
go build ./...
go test ./...
```

## Inputs and outputs

Create an experiment with JSON containing a name, plant, unique culture batches, and protocol. Starting it returns its current state. Observation submissions return the saved observation and any active alerts. Summary and export endpoints return JSON documents derived from stored experiments; no external services or environment variables are required beyond the optional `PORT`.
