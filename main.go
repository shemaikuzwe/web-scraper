package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // needed by sqlc
	"github.com/shemaIkuzwe/scratch/internal/database"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT port not found in env")
	}
	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("DBURL not found in env")
	}
	conn, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatal("Error connecting to database", err)
	}
	db := database.New(conn)
	apiConfig := apiConfig{
		DB: db,
	}
	
	// routes
	router := chi.NewRouter()
	router.Get("/", handler)
	router.Post("/users", apiConfig.createUserHandler)
	router.Get("/users", apiConfig.middleware(apiConfig.getUser))
	router.Get("/user", apiConfig.middleware(apiConfig.getUser))
	router.Get("/posts", apiConfig.middleware(apiConfig.handlerGetUserPosts))
	router.Post("/feeds", apiConfig.middleware(apiConfig.createFeedHandler))
	router.Get("/feeds", apiConfig.getFeedsHandler)
	router.Post("/feed_follows", apiConfig.middleware(apiConfig.createFeedFollowHandler))
	router.Get("/feed_follows", apiConfig.middleware(apiConfig.getFeedFollows))
	router.Delete("/feed_follows/{feedFollowId}", apiConfig.middleware(apiConfig.deleteFeedFollows))
    go startScrapping(db, 10, time.Minute)
	
	server := &http.Server{
		Handler: router,
		Addr:    ":" + port,
	}
	log.Printf("server is running on http://localhost:%v", port)
	connErr := server.ListenAndServe()
	if connErr != nil {
		log.Fatal("Error starting server", connErr)
	}
}
