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

func (ctx *apiConfig) 	createFeedHandler(w http.ResponseWriter, r *http.Request,user database.User) {
	type Body struct {
		Name string `json:"name"`
		Url string  `json:"url"`
	}
	body := Body{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&body)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error passing json %v", err))
		return
	}
	feed, err := ctx.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		Name:      body.Name,
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Url: body.Url,
		UserID: user.ID,
	})
	if err != nil {
		log.Println("Error creating user", err)
	}
	respondWithJson(w, 201,dbFeedToFeed(feed) )
}

func (ctx *apiConfig) getFeedsHandler(w http.ResponseWriter, r *http.Request) {
	feeds, err := ctx.DB.GetFeeds(r.Context())
	if err != nil {
		log.Fatal("Error creating user", err)
	}
	respondWithJson(w, 201,dbFeedsToFeeds(feeds) )
}
