package main

import (
	"log"
	"net/http"
	"os"

	"github.com/christophecraig/megacoinche/backend/internal/database"
	"github.com/christophecraig/megacoinche/backend/internal/handlers"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from any origin for development
		return true
	},
}

func main() {
	// Initialize database
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Default for development
		dsn = "host=localhost user=megacoinche password=secret dbname=megacoinche port=5432 sslmode=disable"
	}
	database.ConnectDB(dsn)

	// Initialize services
	handlers.InitializeUserService(database.DB)

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "OK",
			"service": "megacoinche-backend",
		})
	})

	// Authentication routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", handlers.RegisterUser)
		auth.POST("/login", handlers.LoginUser)
	}

	// WebSocket endpoint for game communication
	r.GET("/ws", func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}
		defer conn.Close()

		// Handle WebSocket communication here
		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				break
			}

			log.Printf("Received message: %s", message)
			
			// Echo the message back
			err = conn.WriteMessage(messageType, message)
			if err != nil {
				log.Printf("WebSocket write error: %v", err)
				break
			}
		}
	})

	// Start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
