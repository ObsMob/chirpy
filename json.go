package main

import (
	"net/http"
	"encoding/json"
)

type chirp struct {
	Body string `json:"body"`
}
type response struct {
	Valid bool `json:"valid"`
}
func decodeJSON(r *http.Request) (chirp, error) {
	decoder := json.NewDecoder(r.Body)
	newChirp := chirp{}
	err := decoder.Decode(&newChirp)

	return newChirp, err
}
func marshalJSON() ([]byte, error) {
	respBody := response{Valid: true}
	return json.Marshal(respBody)
	
}
