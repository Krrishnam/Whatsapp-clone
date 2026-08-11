package models

import (
	"github.com/google/uuid"
	"time"
)

type MessageRead struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MessageID   uuid.UUID `gorm:"type:uuid;not null;index"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;index"`
	DeliveredAt *time.Time
	ReadAt      *time.Time
	CreatedAt   time.Time
	Message     Message `gorm:"foreignKey:MessageID;constraint:OnDelete:CASCADE"`
	User        User    `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}
