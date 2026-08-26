package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"greenhouse-experiment-coordinator/internal/domain"
)

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch domain.CodeOf(err) {
	case "not_found":
		status = http.StatusNotFound
	case "conflict":
		status = http.StatusConflict
	case "invalid_state", "invalid_name", "invalid_plant", "invalid_protocol", "invalid_culture_batches", "invalid_technician", "invalid_observed_at", "invalid_height_cm", "invalid_leaf_count", "invalid_health_score", "invalid_temperature", "invalid_notes", "invalid_acknowledged_by", "invalid_alert":
		status = http.StatusBadRequest
	}
	writeJSON(writer, status, map[string]any{"error": domain.CodeOf(err), "message": domain.MessageOf(err)})
}

func decodeJSON(request *http.Request, target any) error {
	if request.Body == nil {
		return domain.Invalid("body", "request body is required")
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return domain.Invalid("body", "request body is required")
		}
		return domain.Invalid("body", err.Error())
	}
	if decoder.More() {
		return domain.Invalid("body", "request must contain one JSON object")
	}
	return nil
}
