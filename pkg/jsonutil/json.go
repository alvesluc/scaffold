package jsonutil

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const maxBodySize = 1024 * 1024 * 2

func ParseJSON(w http.ResponseWriter, r *http.Request, payload any) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return fmt.Errorf("unsupported Content-Type: expected application/json")
	}

	sizeLimitedBody := http.MaxBytesReader(w, r.Body, maxBodySize)
	defer sizeLimitedBody.Close()

	decoder := json.NewDecoder(sizeLimitedBody)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(payload); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("JSON payload cannot be empty: %w", err)
		}
		return fmt.Errorf("failed to decode JSON payload: %w", err)
	}

	if decoder.More() {
		return fmt.Errorf("request contains unexpected trailing data")
	}

	return nil
}

func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, status int, err error) {
	WriteJSON(w, status, map[string]string{"error": err.Error()})
}

func ParseAndValidatePayload[T any](w http.ResponseWriter, r *http.Request) (*T, bool) {
	var payload T

	if err := ParseJSON(w, r, &payload); err != nil {
		WriteError(w, http.StatusBadRequest, err)
		return nil, false
	}

	if err := Validate.Struct(payload); err != nil {
		WriteError(w, http.StatusBadRequest, err)
		return nil, false
	}

	return &payload, true
}
