package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	// "github.com/nandani-y-meizo/visiter-backend/middleware"
	"shared/pkgs/keys"
	"github.com/nandani-y-meizo/visiter-backend/routes"
	"github.com/nandani-y-meizo/visiter-backend/storage"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	// Connect to MongoDB

	if err := keys.InitKeyPair(); err != nil {
		log.Fatalf("failed to initiate key pair %v", err)
	}

	if err := storage.InitMongo(); err != nil {
		log.Fatalf("Mongo connection failed: %v", err)
	}
	fmt.Println("MongoDB connected")

	// Create main app router
	app := gin.Default()

	// Enable CORS globally
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type, Accept, Origin, X-Requested-With, X-CSRF-Token, X-Company-Code, Authorization, X-Forwarded-Proto"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
	}))

	// Logging middleware
	// app.Use(middleware.RequestLogger())
	app.Use(gin.Recovery())

	// API group
	api := app.Group("/api/v1")
	// api.Use(middleware.AuthcMiddleware())

	// Load routes
	routes.Routes(api)

	// Start server
	server := &http.Server{
		Addr:    ":8085",
		Handler: app,
	}

	fmt.Println("🚀 Server running on :8085")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
