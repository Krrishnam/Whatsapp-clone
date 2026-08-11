package routes

import (
	"github.com/gin-gonic/gin"

	"whatsapp-clone/handlers"
	"whatsapp-clone/middleware"
)

func RegisterUserRoutes(router *gin.RouterGroup) {

	users := router.Group("/users")

	users.Use(middleware.AuthMiddleware())

	{
		users.GET("/me", handlers.GetMe)
		users.GET("/search", handlers.SearchUsers)
	}
}
