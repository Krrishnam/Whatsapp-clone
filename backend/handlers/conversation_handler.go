package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"whatsapp-clone/dto"
	"whatsapp-clone/services"
)

func CreateConversation(c *gin.Context) {

	currentUserID, _ := c.Get("userID")

	var request dto.CreateConversationRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "user_id is required",
		})
		return
	}

	conversation, err := services.CreatePrivateConversation(
		currentUserID.(string),
		request.UserID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"conversation": conversation,
	})
}

func GetConversations(c *gin.Context) {

	userID, _ := c.Get("userID")

	conversations, err := services.GetUserConversations(
		userID.(string),
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"conversations": conversations,
	})
}
