package services

import (
	"errors"
	"strings"

	"github.com/google/uuid"

	"whatsapp-clone/database"
	"whatsapp-clone/models"
)

func GetUserByID(userID string) (*models.User, error) {

	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	var user models.User

	result := database.DB.First(&user, "id = ?", id)

	if result.Error != nil {
		return nil, errors.New("user not found")
	}

	return &user, nil
}

func SearchUsers(query string, currentUserID string) ([]models.User, error) {

	query = strings.TrimSpace(query)

	var users []models.User

	result := database.DB.
		Where(
			"(name ILIKE ? OR email ILIKE ?) AND id != ?",
			"%"+query+"%",
			"%"+query+"%",
			currentUserID,
		).
		Limit(20).
		Find(&users)

	if result.Error != nil {
		return nil, errors.New("failed to search users")
	}

	return users, nil
}
