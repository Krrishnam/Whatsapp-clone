package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"whatsapp-clone/dto"
	"whatsapp-clone/services"
)

func GetMe(c *gin.Context) {

	userID, exists := c.Get("userID")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	user, err := services.GetUserByID(userID.(string))

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := dto.UserResponse{
		ID:             user.ID.String(),
		Name:           user.Name,
		Email:          user.Email,
		ProfilePicture: user.ProfilePicture,
		IsOnline:       user.IsOnline,
		LastSeen:       user.LastSeen.Format("2006-01-02T15:04:05Z07:00"),
	}

	c.JSON(http.StatusOK, gin.H{
		"user": response,
	})
}

func SearchUsers(c *gin.Context) {

	userID, exists := c.Get("userID")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	query := c.Query("query")

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query is required",
		})
		return
	}

	users, err := services.SearchUsers(
		query,
		userID.(string),
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := make([]dto.UserResponse, 0, len(users))

	for _, user := range users {
		response = append(response, dto.UserResponse{
			ID:             user.ID.String(),
			Name:           user.Name,
			Email:          user.Email,
			ProfilePicture: user.ProfilePicture,
			IsOnline:       user.IsOnline,
			LastSeen:       user.LastSeen.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"users": response,
	})
}
