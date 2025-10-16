package main

import (
	"log"
	"os"

	"github.com/ADEMOLA200/hng-stage-zero/middleware"
	"github.com/ADEMOLA200/hng-stage-zero/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize router
	router := gin.Default()

	// Add middleware
	router.Use(middleware.CORS())

	// Setup routes
	routes.SetupRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Profile endpoint available at: http://localhost:%s/me", port)
	
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
