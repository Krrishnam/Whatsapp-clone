package dto

type CreateConversationRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type ConversationUserResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	ProfilePicture string `json:"profile_picture"`
	IsOnline       bool   `json:"is_online"`
}

type ConversationResponse struct {
	ID        string                     `json:"id"`
	Type      string                     `json:"type"`
	Name      string                     `json:"name"`
	Members   []ConversationUserResponse `json:"members"`
	CreatedAt string                     `json:"created_at"`
}
