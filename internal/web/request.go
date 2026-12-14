package web

import (
	"encoding/json"
	"net/http"
)

const maxBody = 1 << 16

// decode reads the JSON of a request, and answers itself when it cannot.
func decode[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var given T
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&given); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return given, false
	}

	return given, true
}

func respond(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(body)
}
