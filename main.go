package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
    _"github.com/lib/pq"
	"github.com/go-chi/chi"
	"github.com/joho/godotenv"
	"github.com/shemaIkuzwe/scratch/internal/database"
)
type apiConfig struct{
	DB *database.Queries
}
func main() {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT port not found in env")
	}
	dbUrl :=os.Getenv("DB_URL");
	if dbUrl == "" {
		log.Fatal("DBURL not found in env")
	}
	conn,err:=sql.Open("postgres",dbUrl)
	if err!=nil {
		log.Fatal("Error connecting to database",err)
	}
	apiConfig:=apiConfig{
		DB: database.New(conn),
	}
    // routes
	router := chi.NewRouter()
	router.Get("/",handler)
	router.Post("/users",apiConfig.createUserHandler)


	server := &http.Server{
		Handler: router,
		Addr:    ":" + port,
	}
	log.Printf("server is running on http://localhost:%v",port)
	connErr:=server.ListenAndServe()
	if connErr!=nil {
		log.Fatal("Error starting server",connErr)
	}
}
