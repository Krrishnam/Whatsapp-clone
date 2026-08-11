package websocket

type IncomingMessage struct {
	Type           string `json:"type"`
	ConversationID string `json:"conversation_id"`
	ReceiverID     string `json:"receiver_id"`
	Content        string `json:"content"`
	MessageType    string `json:"message_type"`
}

type OutgoingMessage struct {
	Type           string `json:"type"`
	ID             string `json:"id"`
	ConversationID string `json:"conversation_id"`
	SenderID       string `json:"sender_id"`
	Content        string `json:"content"`
	MessageType    string `json:"message_type"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

type BroadcastMessage struct {
	ReceiverID string
	Data       []byte
}
