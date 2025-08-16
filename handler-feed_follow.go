package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/shemaIkuzwe/scratch/internal/database"
)

func (ctx *apiConfig) createFeedFollowHandler(w http.ResponseWriter, r *http.Request, user database.User) {
	type Body struct {
		FeedId uuid.UUID `json:"feed_id"`
	}
	body := Body{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&body)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error passing json %v", err))
		return
	}
	feedFollow, dbErr := ctx.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:    body.FeedId,
		UserID:    user.ID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})
	if dbErr != nil {
		respondWithError(w, 400, dbErr.Error())
	}
	respondWithJson(w, 201, dbFeedFollowToFeedFollow(feedFollow))
}

func (ctx *apiConfig) getFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollows, dbErr := ctx.DB.GetFeedFollows(r.Context(), user.ID)
	if dbErr != nil {
		respondWithError(w, 400, dbErr.Error())
	}
	respondWithJson(w, 200, dbFeedFollowsToFeedFollows(feedFollows))
}
func (ctx *apiConfig) deleteFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollowIdStr := chi.URLParam(r, "feedFollowId")
	if feedFollowIdStr == "" {
		respondWithError(w, 400, "Invalid feedFollowId")
		return
	}
	feedFollowId, err := uuid.Parse(feedFollowIdStr)
	if err != nil {
		respondWithError(w, 400, "Invalid feedFollowId")
		return
	}
	ctx.DB.DeleteFeed(r.Context(), database.DeleteFeedParams{ID: feedFollowId,UserID: user.ID})
	respondWithJson(w, 200, "Feed deleted")
}
