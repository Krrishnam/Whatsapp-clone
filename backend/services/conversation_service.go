package services

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"whatsapp-clone/database"
	"whatsapp-clone/models"
)

func CreatePrivateConversation(
	currentUserID string,
	otherUserID string,
) (*models.Conversation, error) {

	currentID, err := uuid.Parse(currentUserID)
	if err != nil {
		return nil, errors.New("invalid current user ID")
	}

	otherID, err := uuid.Parse(otherUserID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	if currentID == otherID {
		return nil, errors.New("cannot create conversation with yourself")
	}

	// Check whether conversation already exists
	var conversation models.Conversation

	err = database.DB.
		Joins("JOIN conversation_members cm1 ON cm1.conversation_id = conversations.id").
		Joins("JOIN conversation_members cm2 ON cm2.conversation_id = conversations.id").
		Where(
			"conversations.type = ? AND cm1.user_id = ? AND cm2.user_id = ?",
			models.ConversationPrivate,
			currentID,
			otherID,
		).
		Preload("Members.User").
		First(&conversation).Error

	if err == nil {
		return &conversation, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("failed to check existing conversation")
	}

	// Create new conversation
	conversation = models.Conversation{
		ID:   uuid.New(),
		Type: models.ConversationPrivate,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {

		if err := tx.Create(&conversation).Error; err != nil {
			return err
		}

		members := []models.ConversationMember{
			{
				ID:             uuid.New(),
				ConversationID: conversation.ID,
				UserID:         currentID,
			},
			{
				ID:             uuid.New(),
				ConversationID: conversation.ID,
				UserID:         otherID,
			},
		}

		return tx.Create(&members).Error
	})

	if err != nil {
		return nil, errors.New("failed to create conversation")
	}

	database.DB.
		Preload("Members.User").
		First(&conversation, "id = ?", conversation.ID)

	return &conversation, nil
}

func GetUserConversations(userID string) ([]models.Conversation, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	var conversations []models.Conversation

	result := database.DB.
		Joins("JOIN conversation_members cm ON cm.conversation_id = conversations.id").
		Where("cm.user_id = ?", id).
		Preload("Members.User").
		Order("conversations.updated_at DESC").
		Find(&conversations)

	if result.Error != nil {
		return nil, errors.New("failed to fetch conversations")
	}

	// Get latest message for every conversation
	for i := range conversations {
		var latestMessage models.Message

		result := database.DB.
			Where("conversation_id = ?", conversations[i].ID).
			Order("created_at DESC").
			First(&latestMessage)

		if result.Error == nil {
			conversations[i].LatestMessage = &latestMessage
		} else if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("failed to fetch latest message")
		}
	}

	return conversations, nil
}

func GetConversationRecipients(
	conversationID string,
	senderID string,
) ([]string, error) {

	conversationUUID, err := uuid.Parse(conversationID)
	if err != nil {
		return nil, errors.New("invalid conversation ID")
	}

	senderUUID, err := uuid.Parse(senderID)
	if err != nil {
		return nil, errors.New("invalid sender ID")
	}

	var members []models.ConversationMember

	result := database.DB.
		Where(
			"conversation_id = ? AND user_id != ?",
			conversationUUID,
			senderUUID,
		).
		Find(&members)

	if result.Error != nil {
		return nil, errors.New("failed to find conversation recipients")
	}

	receivers := make([]string, 0, len(members))

	for _, member := range members {
		receivers = append(
			receivers,
			member.UserID.String(),
		)
	}

	return receivers, nil
}
