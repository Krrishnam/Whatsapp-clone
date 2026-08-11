package websocket

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	gorilla "github.com/gorilla/websocket"

	"whatsapp-clone/config"
	"whatsapp-clone/services"
)

var upgrader = gorilla.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWebSocket(hub *Hub) gin.HandlerFunc {

	return func(c *gin.Context) {

		// Get JWT from query parameter
		tokenString := c.Query("token")

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "WebSocket token required",
			})
			return
		}

		// Validate JWT
		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (interface{}, error) {

				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}

				return []byte(config.GetJWTSecret()), nil
			},
		)

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		// Get JWT claims
		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token claims",
			})
			return
		}

		// Get user ID
		userID, ok := claims["user_id"].(string)

		if !ok || userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid user ID",
			})
			return
		}

		// Upgrade HTTP connection to WebSocket
		conn, err := upgrader.Upgrade(
			c.Writer,
			c.Request,
			nil,
		)

		if err != nil {
			return
		}

		// Create WebSocket client
		client := &Client{
			Hub:    hub,
			Conn:   conn,
			Send:   make(chan []byte, 256),
			UserID: userID,
		}

		// Set user online
		services.SetUserOnline(userID)

		// Set user offline when disconnected
		client.OnDisconnect = func(client *Client) {
			services.SetUserOffline(client.UserID)
		}

		// Handle incoming WebSocket messages
		client.HandleMessage = func(client *Client, data []byte) {

			var incoming IncomingMessage

			// Parse incoming JSON
			err := json.Unmarshal(data, &incoming)

			if err != nil {
				return
			}

			// Handle typing events
			if incoming.Type == "typing" ||
				incoming.Type == "stop_typing" {

				if incoming.ConversationID == "" {
					return
				}

				receivers, err := services.GetConversationRecipients(
					incoming.ConversationID,
					client.UserID,
				)

				if err != nil {
					return
				}

				event := OutgoingMessage{
					Type:           incoming.Type,
					ConversationID: incoming.ConversationID,
					SenderID:       client.UserID,
				}

				response, err := json.Marshal(event)

				if err != nil {
					return
				}

				for _, receiverID := range receivers {

					hub.Broadcast <- &BroadcastMessage{
						ReceiverID: receiverID,
						Data:       response,
					}
				}

				return
			}

			// Validate normal message
			if incoming.ConversationID == "" ||
				incoming.Content == "" {
				return
			}

			// Save message to PostgreSQL
			message, err := services.SendMessage(
				client.UserID,
				incoming.ConversationID,
				incoming.Content,
				incoming.MessageType,
			)

			if err != nil {
				return
			}

			// Create outgoing message
			outgoing := OutgoingMessage{
				Type:           "message",
				ID:             message.ID.String(),
				ConversationID: message.ConversationID.String(),
				SenderID:       message.SenderID.String(),
				Content:        message.Content,
				MessageType:    string(message.MessageType),
				Status:         string(message.Status),
				CreatedAt: message.CreatedAt.Format(
					"2006-01-02T15:04:05Z07:00",
				),
			}

			// Convert to JSON
			response, err := json.Marshal(outgoing)

			if err != nil {
				return
			}

			// Find conversation recipients
			receivers, err := services.GetConversationRecipients(
				incoming.ConversationID,
				client.UserID,
			)

			if err != nil {
				return
			}

			// Send to receivers
			for _, receiverID := range receivers {

				hub.Broadcast <- &BroadcastMessage{
					ReceiverID: receiverID,
					Data:       response,
				}
			}

			// Send confirmed message back to sender
			client.Send <- response
		}

		// Register client with Hub
		hub.Register <- client

		// Start WebSocket pumps
		go client.WritePump()
		go client.ReadPump()
	}
}
