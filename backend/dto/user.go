package dto

type UserResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	ProfilePicture string `json:"profile_picture"`
	IsOnline       bool   `json:"is_online"`
	LastSeen       string `json:"last_seen"`
}
