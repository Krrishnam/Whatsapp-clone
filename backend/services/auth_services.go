package services

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"whatsapp-clone/database"
	"whatsapp-clone/models"
)

func RegisterUser(name, email, password string) (*models.User, error) {

	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	// Check if email already exists
	var existingUser models.User

	result := database.DB.
		Where("email = ?", email).
		First(&existingUser)

	if result.Error == nil {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := models.User{
		ID:       uuid.New(),
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		IsOnline: false,
	}

	result = database.DB.Create(&user)

	if result.Error != nil {
		return nil, errors.New("failed to create user")
	}

	return &user, nil
}

func LoginUser(email, password string) (*models.User, string, error) {

	email = strings.ToLower(strings.TrimSpace(email))

	var user models.User

	result := database.DB.
		Where("email = ?", email).
		First(&user)

	if result.Error != nil {
		return nil, "", errors.New("invalid email or password")
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	token, err := GenerateToken(user.ID.String())

	if err != nil {
		return nil, "", errors.New("failed to generate token")
	}

	return &user, token, nil
}
