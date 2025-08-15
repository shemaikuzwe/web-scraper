package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT port not found in env")
	}
	router := chi.NewRouter()
	router.Get("/",handler)
	server := &http.Server{
		Handler: router,
		Addr:    ":" + port,
	}
	log.Printf("server is running on http://localhost:%v",port)
	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
