package routes

import (
	"github.com/gin-gonic/gin"

	"whatsapp-clone/handlers"
	"whatsapp-clone/middleware"
)

func RegisterConversationRoutes(router *gin.RouterGroup) {

	conversations := router.Group("/conversations")

	conversations.Use(middleware.AuthMiddleware())

	{
		conversations.POST("", handlers.CreateConversation)
		conversations.GET("", handlers.GetConversations)
	}
}
