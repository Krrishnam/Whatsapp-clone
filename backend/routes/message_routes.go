package routes

import (
	"github.com/gin-gonic/gin"

	"whatsapp-clone/handlers"
	"whatsapp-clone/middleware"
)

func RegisterMessageRoutes(router *gin.RouterGroup) {

	messages := router.Group("/messages")

	messages.Use(middleware.AuthMiddleware())

	{
		messages.POST("", handlers.SendMessage)
		messages.GET("/:id", handlers.GetMessages)
		messages.DELETE("/:id", handlers.DeleteMessage)
		messages.POST("/:id/delivered", handlers.MarkDelivered)
		messages.POST("/:id/read", handlers.MarkRead)
	}
}
