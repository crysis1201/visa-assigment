package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/eazhilamuthan/visa-assesment/internal/handler"
	"github.com/eazhilamuthan/visa-assesment/internal/store"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "transactions.db"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	s, err := store.New(dbPath)
	if err != nil {
		log.Fatalf("failed to initialize store: %v", err)
	}
	defer s.Close()

	r := gin.Default()
	h := handler.New(s)
	h.RegisterRoutes(r)

	log.Printf("Starting server on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
