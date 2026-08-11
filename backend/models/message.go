package models

import (
	"time"

	"github.com/google/uuid"
)

type MessageType string

const (
	MessageText  MessageType = "text"
	MessageImage MessageType = "image"
	MessageFile  MessageType = "file"
)

type MessageStatus string

const (
	MessageSent       MessageStatus = "sent"
	MessageDelivered  MessageStatus = "delivered"
	MessageStatusRead MessageStatus = "read"
)

type Message struct {
	ID             uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ConversationID uuid.UUID     `gorm:"type:uuid;not null;index"`
	SenderID       uuid.UUID     `gorm:"type:uuid;not null;index"`
	Content        string        `gorm:"type:text"`
	MessageType    MessageType   `gorm:"type:varchar(20);not null;default:'text'"`
	Status         MessageStatus `gorm:"type:varchar(20);not null;default:'sent'"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Sender         User `gorm:"foreignKey:SenderID"`
}
