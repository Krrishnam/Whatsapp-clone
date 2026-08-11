package routes

import (
	"github.com/gin-gonic/gin"

	"whatsapp-clone/handlers"
)

func RegisterAuthRoutes(router *gin.RouterGroup) {

	auth := router.Group("/auth")

	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}
}
