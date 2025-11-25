package main

import (
	"log"
	"os"

	"shopping-cart/config"
	"shopping-cart/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database (SQLite - no external server needed)
	if err := config.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Setup Gin router
	r := gin.Default()

	// Setup routes
	routes.SetupRoutes(r)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("=================================")
	log.Printf("Server starting on http://localhost:%s", port)
	log.Printf("=================================")

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
