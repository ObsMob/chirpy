package main

import (
	"net/http"
)

const maxChirpLength = 140

func validateHandler(w http.ResponseWriter, r *http.Request) {
	newChirp, err := decodeJSON(r)
	if err != nil {
		respondWithError(w, 500, "Error decoding JSON")
		return
	}
	if len(newChirp.Body) > maxChirpLength {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	data, err := marshalJSON()
	if err != nil {
		respondWithError(w, 500, "Error marshalling JSON")
		return
	}
	respondWithJSON(w, 200, data)
}
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	w.Write([]byte("OK"))
}
func respondWithError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(msg))
}
func respondWithJSON(w http.ResponseWriter, code int, data []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}