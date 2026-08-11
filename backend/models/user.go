package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name           string    `gorm:"not null"`
	Email          string    `gorm:"uniqueIndex;not null"`
	Password       string    `gorm:"not null"`
	ProfilePicture string
	IsOnline       bool `gorm:"default:false"`
	LastSeen       time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
