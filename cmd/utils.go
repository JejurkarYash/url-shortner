package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
)

// Generic function for writing the JSON Responses
func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

// Error Handlers
func WriteError(w http.ResponseWriter, status int, message string) {

	type ErrorResponse struct {
		Error string `json:"error"`
	}
	WriteJSON(w, status, ErrorResponse{Error: message})
}

// Generating the slug
func GenerateSlug(url string, length int) string {

	hash := sha256.Sum256([]byte(url))
	fmt.Println("Hash: ", hash)
	encoding := base64.RawURLEncoding.EncodeToString(hash[:])
	fmt.Println("encoding : ", encoding[:8])

	return "hash"
}
