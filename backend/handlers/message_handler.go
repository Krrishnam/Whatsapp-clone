package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"whatsapp-clone/dto"
	"whatsapp-clone/services"
)

func SendMessage(c *gin.Context) {

	userID, _ := c.Get("userID")

	var request dto.SendMessageRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid message data",
		})
		return
	}

	message, err := services.SendMessage(
		userID.(string),
		request.ConversationID,
		request.Content,
		request.MessageType,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := dto.MessageResponse{
		ID:             message.ID.String(),
		ConversationID: message.ConversationID.String(),
		SenderID:       message.SenderID.String(),
		Content:        message.Content,
		MessageType:    string(message.MessageType),
		Status:         string(message.Status),
		CreatedAt:      message.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": response,
	})
}

func GetMessages(c *gin.Context) {

	userID, _ := c.Get("userID")

	conversationID := c.Param("id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))

	messages, err := services.GetConversationMessages(
		conversationID,
		userID.(string),
		page,
		limit,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := make([]dto.MessageResponse, 0, len(messages))

	for _, message := range messages {

		response = append(response, dto.MessageResponse{
			ID:             message.ID.String(),
			ConversationID: message.ConversationID.String(),
			SenderID:       message.SenderID.String(),
			Content:        message.Content,
			MessageType:    string(message.MessageType),
			Status:         string(message.Status),
			CreatedAt:      message.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": response,
		"page":     page,
		"limit":    limit,
	})
}

func DeleteMessage(c *gin.Context) {

	userID, _ := c.Get("userID")

	messageID := c.Param("id")

	err := services.DeleteMessage(
		messageID,
		userID.(string),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Message deleted successfully",
	})
}

func MarkDelivered(c *gin.Context) {

	userID, _ := c.Get("userID")

	messageID := c.Param("id")

	err := services.MarkMessageDelivered(
		messageID,
		userID.(string),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Message marked as delivered",
	})
}

func MarkRead(c *gin.Context) {

	userID, _ := c.Get("userID")

	messageID := c.Param("id")

	err := services.MarkMessageRead(
		messageID,
		userID.(string),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Message marked as read",
	})
}
