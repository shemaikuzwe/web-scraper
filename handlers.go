package main

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/shemaIkuzwe/scratch/internal/database"
	"log"
	"net/http"
	"time"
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
		log.Println("Error creating user", err)
	}
	respondWithJson(w, 201, dbUserToUser(user))
}
func (ctx *apiConfig) getUsers(w http.ResponseWriter, r *http.Request) {

	users, err := ctx.DB.GetUsers(r.Context())
	if err != nil {
		log.Println("Error fetching users", err)
	}
	respondWithJson(w, 201, users)
}

func (ctx *apiConfig) getUser(w http.ResponseWriter, r *http.Request, user database.User) {
	respondWithJson(w, 200, dbUserToUser(user))
}
func (ctx *apiConfig) handlerGetUserPosts(w http.ResponseWriter, r *http.Request, user database.User) {
	posts, err := ctx.DB.GetPostForUser(r.Context(), database.GetPostForUserParams{
		UserID: user.ID,
		Limit:  10,
	})
	if err != nil {
		log.Println("Error fetching users", err)
		return
	}

	respondWithJson(w, 200, dbPostsToPosts(posts))
}
