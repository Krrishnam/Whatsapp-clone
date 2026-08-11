package models

import (
	"time"

	"github.com/google/uuid"
)

type ConversationType string

const (
	ConversationPrivate ConversationType = "private"
	ConversationGroup   ConversationType = "group"
)

type Conversation struct {
	ID        uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Type      ConversationType `gorm:"type:varchar(20);not null"`
	Name      string           `gorm:"type:varchar(100)"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Members   []ConversationMember `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}

type ConversationMember struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ConversationID uuid.UUID `gorm:"type:uuid;not null;index"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;index"`
	JoinedAt       time.Time
	User           User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}
