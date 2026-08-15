package main

import (
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
	"whatsapp-clone/database"
	"whatsapp-clone/middleware"
	"whatsapp-clone/models"
	"whatsapp-clone/routes"
	"whatsapp-clone/websocket"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		c.Writer.Header().Set(
			"Access-Control-Allow-Origin",
			"http://localhost:3000",
		)

		c.Writer.Header().Set(
			"Access-Control-Allow-Credentials",
			"true",
		)

		c.Writer.Header().Set(
			"Access-Control-Allow-Headers",
			"Origin, Content-Type, Accept, Authorization",
		)

		c.Writer.Header().Set(
			"Access-Control-Allow-Methods",
			"GET, POST, PUT, DELETE, OPTIONS",
		)

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func main() {

	// Connect to PostgreSQL
	database.ConnectDB()

	// Database migrations
	err := database.DB.AutoMigrate(
		&models.User{},
		&models.Conversation{},
		&models.ConversationMember{},
		&models.Message{},
		&models.MessageRead{},
	)

	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println(
		"Database migration completed successfully 🚀",
	)

	// Create router
	router := gin.Default()

	// CORS
	router.Use(CORSMiddleware())

	// Create WebSocket hub
	hub := websocket.NewHub()

	go hub.Run()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "WhatsApp Clone Backend is running 🚀",
		})
	})

	// API v1
	api := router.Group("/api/v1")

	// Auth
	routes.RegisterAuthRoutes(api)

	// Users
	routes.RegisterUserRoutes(api)

	// Conversations
	routes.RegisterConversationRoutes(api)

	// Messages
	routes.RegisterMessageRoutes(api)

	// Protected test route
	protected := api.Group("/protected")

	protected.Use(middleware.AuthMiddleware())

	protected.GET("/test", func(c *gin.Context) {

		userID, _ := c.Get("userID")

		c.JSON(http.StatusOK, gin.H{
			"message": "You are authenticated 🚀",
			"user_id": userID,
		})
	})

	// WebSocket
	ws := api.Group("/ws")

	ws.GET("", websocket.HandleWebSocket(hub))

	log.Println(
		"Server running on http://localhost:8080",
	)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(
			"Failed to start server:",
			err,
		)
	}
}