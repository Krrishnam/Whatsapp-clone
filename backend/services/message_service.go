package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"whatsapp-clone/database"
	"whatsapp-clone/models"
)

func SendMessage(
	senderID string,
	conversationID string,
	content string,
	messageType string,
) (*models.Message, error) {

	senderUUID, err := uuid.Parse(senderID)
	if err != nil {
		return nil, errors.New("invalid sender ID")
	}

	conversationUUID, err := uuid.Parse(conversationID)
	if err != nil {
		return nil, errors.New("invalid conversation ID")
	}

	if content == "" {
		return nil, errors.New("message cannot be empty")
	}

	// Verify sender is a conversation member
	var member models.ConversationMember

	err = database.DB.
		Where(
			"conversation_id = ? AND user_id = ?",
			conversationUUID,
			senderUUID,
		).
		First(&member).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("you are not a member of this conversation")
	}

	if err != nil {
		return nil, errors.New("failed to verify conversation membership")
	}

	if messageType == "" {
		messageType = string(models.MessageText)
	}

	message := &models.Message{
		ID:             uuid.New(),
		ConversationID: conversationUUID,
		SenderID:       senderUUID,
		Content:        content,
		MessageType:    models.MessageType(messageType),
		Status:         models.MessageSent,
	}

	if err := database.DB.Create(message).Error; err != nil {
		return nil, errors.New("failed to save message")
	}

	// Update conversation timestamp
	database.DB.Model(&models.Conversation{}).
		Where("id = ?", conversationUUID).
		Update("updated_at", message.CreatedAt)

	return message, nil
}

func MarkMessageDelivered(messageID string, userID string) error {

	messageUUID, err := uuid.Parse(messageID)
	if err != nil {
		return errors.New("invalid message ID")
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	now := time.Now()

	var read models.MessageRead

	result := database.DB.
		Where(
			"message_id = ? AND user_id = ?",
			messageUUID,
			userUUID,
		).
		First(&read)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {

		read = models.MessageRead{
			ID:          uuid.New(),
			MessageID:   messageUUID,
			UserID:      userUUID,
			DeliveredAt: &now,
		}

		return database.DB.Create(&read).Error
	}

	if result.Error != nil {
		return result.Error
	}

	if read.DeliveredAt == nil {
		return database.DB.
			Model(&read).
			Update("delivered_at", now).
			Error
	}

	return nil
}

func MarkMessageRead(messageID string, userID string) error {

	messageUUID, err := uuid.Parse(messageID)
	if err != nil {
		return errors.New("invalid message ID")
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	now := time.Now()

	var read models.MessageRead

	result := database.DB.
		Where(
			"message_id = ? AND user_id = ?",
			messageUUID,
			userUUID,
		).
		First(&read)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {

		read = models.MessageRead{
			ID:          uuid.New(),
			MessageID:   messageUUID,
			UserID:      userUUID,
			DeliveredAt: &now,
			ReadAt:      &now,
		}

		return database.DB.Create(&read).Error
	}

	if result.Error != nil {
		return result.Error
	}

	return database.DB.
		Model(&read).
		Updates(map[string]interface{}{
			"delivered_at": now,
			"read_at":      now,
		}).
		Error
}

func DeleteMessage(messageID string, userID string) error {

	messageUUID, err := uuid.Parse(messageID)
	if err != nil {
		return errors.New("invalid message ID")
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	var message models.Message

	result := database.DB.
		Where(
			"id = ? AND sender_id = ?",
			messageUUID,
			userUUID,
		).
		First(&message)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return errors.New("message not found or you are not the sender")
	}

	if result.Error != nil {
		return errors.New("failed to find message")
	}

	if err := database.DB.Delete(&message).Error; err != nil {
		return errors.New("failed to delete message")
	}

	return nil
}

func GetConversationMessages(
	conversationID string,
	userID string,
	page int,
	limit int,
) ([]models.Message, error) {

	conversationUUID, err := uuid.Parse(conversationID)
	if err != nil {
		return nil, errors.New("invalid conversation ID")
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	// Verify membership
	var member models.ConversationMember

	err = database.DB.
		Where(
			"conversation_id = ? AND user_id = ?",
			conversationUUID,
			userUUID,
		).
		First(&member).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("you are not a member of this conversation")
	}

	if err != nil {
		return nil, errors.New("failed to verify membership")
	}

	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 30
	}

	offset := (page - 1) * limit

	var messages []models.Message

	result := database.DB.
		Where("conversation_id = ?", conversationUUID).
		Preload("Sender").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&messages)

	if result.Error != nil {
		return nil, errors.New("failed to fetch messages")
	}

	return messages, nil
}
