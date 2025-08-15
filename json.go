package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	if code > 499 {
		log.Println("Responding with 500 error:", msg)
	}
	type errResponse struct {
		Error string `jsons:"error"`
	}
	respondWithJson(w, code, errResponse{
		Error: msg,
	})

}

func respondWithJson(w http.ResponseWriter, code int, paylod interface{}) {

	data, err := json.Marshal(paylod)
	if err != nil {
		w.WriteHeader(500)
		log.Println("Failed to marshol json res", err)
		return
	}
	w.Header().Add("Content-Type", "applications/json")
	w.WriteHeader(code)
	w.Write(data)
}
