package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/shemaIkuzwe/scratch/internal/database"
)

func handler(w http.ResponseWriter, r *http.Request) {
	respondWithJson(w, 200, struct{}{})
}
func (ctx *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
	type Body struct {
		Name string
	}
	body := Body{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&body)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error passing json %v", err))
		return
	}
	user, err := ctx.DB.CreateUser(r.Context(), database.CreateUserParams{
		Name:      body.Name,
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})
	if err != nil {
		log.Fatal("Error creating user", err)
	}
	respondWithJson(w, 200, dbUserToUser(user))
}
