package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/felrfn/hanabi/pkg/deletion"
)

type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
	Params  map[string]any    `json:"params,omitempty"`
}

type errorEnvelope struct {
	Error ErrorBody `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeErrorWith(w, status, ErrorBody{Code: code, Message: message})
}

func writeFieldError(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	writeErrorWith(w, status, ErrorBody{Code: code, Message: message, Fields: fields})
}

func writeErrorWith(w http.ResponseWriter, status int, body ErrorBody) {
	writeJSON(w, status, errorEnvelope{Error: body})
}

func decodeJSON(r *http.Request, dest any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dest)
}

func writeDeletionOutcome(w http.ResponseWriter, outcome deletion.Outcome) {
	writeJSON(w, http.StatusOK, map[string]any{"outcome": outcome})
}
