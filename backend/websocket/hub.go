package websocket

import "sync"

type Hub struct {
	Clients map[string]map[*Client]bool

	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan *BroadcastMessage

	mu sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[string]map[*Client]bool),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan *BroadcastMessage),
	}
}

func (h *Hub) Run() {

	for {
		select {

		case client := <-h.Register:

			h.mu.Lock()

			if h.Clients[client.UserID] == nil {
				h.Clients[client.UserID] = make(map[*Client]bool)
			}

			h.Clients[client.UserID][client] = true

			h.mu.Unlock()

		case client := <-h.Unregister:

			h.mu.Lock()

			if clients, exists := h.Clients[client.UserID]; exists {

				delete(clients, client)

				if len(clients) == 0 {
					delete(h.Clients, client.UserID)
				}
			}

			h.mu.Unlock()

		case message := <-h.Broadcast:

			h.mu.RLock()

			clients := h.Clients[message.ReceiverID]

			for client := range clients {
				select {
				case client.Send <- message.Data:
				default:
				}
			}

			h.mu.RUnlock()
		}
	}
}
