package websocket

import (
	"log"

	"github.com/gorilla/websocket"
)

type Client struct {
	Hub  *Hub
	Conn *websocket.Conn
	Send chan []byte

	UserID string

	HandleMessage func(*Client, []byte)
	OnDisconnect  func(*Client)
}

func (c *Client) ReadPump() {

	defer func() {

		if c.OnDisconnect != nil {
			c.OnDisconnect(c)
		}

		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {

		_, message, err := c.Conn.ReadMessage()

		if err != nil {
			log.Println("WebSocket read error:", err)
			break
		}

		if c.HandleMessage != nil {
			c.HandleMessage(c, message)
		}
	}
}

func (c *Client) WritePump() {

	defer c.Conn.Close()

	for {

		message, ok := <-c.Send

		if !ok {
			return
		}

		err := c.Conn.WriteMessage(
			websocket.TextMessage,
			message,
		)

		if err != nil {
			log.Println("WebSocket write error:", err)
			return
		}
	}
}
