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

func main() {

	// Connect to PostgreSQL
	database.ConnectDB()

	// Run database migrations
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

	log.Println("Database migration completed successfully 🚀")

	// Create Gin router
	router := gin.Default()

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

	// Authentication routes
	routes.RegisterAuthRoutes(api)
	routes.RegisterUserRoutes(api)
	routes.RegisterConversationRoutes(api)
	routes.RegisterMessageRoutes(api)

	// Protected routes
	protected := api.Group("/protected")

	protected.Use(middleware.AuthMiddleware())

	protected.GET("/test", func(c *gin.Context) {

		userID, _ := c.Get("userID")

		c.JSON(http.StatusOK, gin.H{
			"message": "You are authenticated 🚀",
			"user_id": userID,
		})
	})

	ws := api.Group("/ws")

	ws.GET("", websocket.HandleWebSocket(hub))

	// Start server
	log.Println("Server running on http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
