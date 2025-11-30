package main

import (
	"log"
	"net/http"

	"github.com/christophecraig/megacoinche/backend/internal/config"
	"github.com/christophecraig/megacoinche/backend/internal/database"
	"github.com/christophecraig/megacoinche/backend/internal/handlers"
	"github.com/christophecraig/megacoinche/backend/internal/middleware"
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
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database
	database.ConnectDB(cfg.DatabaseURL)

	// Initialize services - pass the DB to handlers
	handlers.SetDB(database.DB)

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", cfg.FrontendURL)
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
			"timestamp": c.Request.RequestURI,
		})
	})

	// Public routes (no authentication required)
	public := r.Group("/")
	{
		public.POST("/auth/register", handlers.RegisterUser)
		public.POST("/auth/login", handlers.LoginUser)
	}

	// Protected routes (authentication required)
	protected := r.Group("/")
	protected.Use(middleware.JWTMiddleware())
	{
		// Game routes
		games := protected.Group("/games")
		{
			games.POST("/", handlers.CreateGame)           // Create a new game
			games.GET("/:id", handlers.GetGame)            // Get specific game
			games.GET("/", handlers.GetAvailableGames)     // Get list of available games
			games.POST("/:id/join", handlers.JoinGame)     // Join a game
			games.POST("/:id/start", handlers.StartGame)   // Start a game
			games.POST("/:id/play-card", handlers.PlayCard) // Play a card
			games.POST("/:id/bid", handlers.MakeBid)      // Make a bid in coinche
			games.POST("/:id/declare", handlers.DeclareTrump) // Declare trump
		}

		// Profile routes
		protected.GET("/profile", func(c *gin.Context) {
			// Retrieve user information from context
			userID, _ := c.Get("user_id")
			username, _ := c.Get("username")
			email, _ := c.Get("email")

			c.JSON(http.StatusOK, gin.H{
				"user_id":  userID,
				"username": username,
				"email":    email,
				"message":  "Profile data retrieved successfully",
			})
		})
	}

	// WebSocket endpoint for real-time game communication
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
	log.Printf("Starting server on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
