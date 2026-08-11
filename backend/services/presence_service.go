package services

import (
	"time"

	"github.com/google/uuid"

	"whatsapp-clone/database"
	"whatsapp-clone/models"
)

func SetUserOnline(userID string) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	return database.DB.
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_online": true,
			"last_seen": time.Now(),
		}).Error
}

func SetUserOffline(userID string) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	return database.DB.
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_online": false,
			"last_seen": time.Now(),
		}).Error
}
