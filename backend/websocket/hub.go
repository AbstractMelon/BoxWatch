package websocket

import (
	"encoding/json"
	"sync"

	"boxwatch/logging"
	"boxwatch/models"

	"github.com/gorilla/websocket"
)

type Client struct {
	ID   string
	Conn *websocket.Conn
	Send chan []byte
	Hub  *Hub
	Room string
}

type Hub struct {
	Clients       map[*Client]bool
	Rooms         map[string]map[*Client]bool
	Register      chan *Client
	Unregister    chan *Client
	Broadcast     chan []byte
	RoomBroadcast chan RoomMessage
	mu            sync.RWMutex
}

type RoomMessage struct {
	Room    string
	Message []byte
}

func NewHub() *Hub {
	return &Hub{
		Clients:       make(map[*Client]bool),
		Rooms:         make(map[string]map[*Client]bool),
		Register:      make(chan *Client, 256),
		Unregister:    make(chan *Client, 256),
		Broadcast:     make(chan []byte, 256),
		RoomBroadcast: make(chan RoomMessage, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client] = true
			if client.Room != "" {
				if h.Rooms[client.Room] == nil {
					h.Rooms[client.Room] = make(map[*Client]bool)
				}
				h.Rooms[client.Room][client] = true
			}
			clientCount := len(h.Clients)
			h.mu.Unlock()
			logging.WS("REGISTER", "client=%s room=%s total=%d", client.ID[:8], client.Room, clientCount)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				if client.Room != "" && h.Rooms[client.Room] != nil {
					delete(h.Rooms[client.Room], client)
				}
				close(client.Send)
			}
			clientCount := len(h.Clients)
			h.mu.Unlock()
			logging.WS("UNREGISTER", "client=%s total=%d", client.ID[:8], clientCount)

		case message := <-h.Broadcast:
			h.mu.RLock()
			// Collect clients that fail to receive
			var deadClients []*Client
			for client := range h.Clients {
				select {
				case client.Send <- message:
				default:
					deadClients = append(deadClients, client)
				}
			}
			clientCount := len(h.Clients)
			h.mu.RUnlock()
			// Clean up dead clients outside the read lock
			for _, client := range deadClients {
				logging.WS("DEAD_CLIENT", "client=%s (send buffer full)", client.ID[:8])
				h.Unregister <- client
			}
			logging.WS("BROADCAST", "sent to %d clients (%d bytes)", clientCount, len(message))

		case roomMsg := <-h.RoomBroadcast:
			h.mu.RLock()
			var deadClients []*Client
			roomClientCount := 0
			if clients, ok := h.Rooms[roomMsg.Room]; ok {
				roomClientCount = len(clients)
				for client := range clients {
					select {
					case client.Send <- roomMsg.Message:
					default:
						deadClients = append(deadClients, client)
					}
				}
			}
			h.mu.RUnlock()
			for _, client := range deadClients {
				logging.WS("DEAD_CLIENT", "client=%s room=%s", client.ID[:8], roomMsg.Room)
				h.Unregister <- client
			}
			logging.WS("ROOM_CAST", "room=%s clients=%d (%d bytes)", roomMsg.Room, roomClientCount, len(roomMsg.Message))
		}
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logging.Error("WebSocket read error for client %s: %v", c.ID[:8], err)
			}
			break
		}
	}
}

func (c *Client) WritePump() {
	defer func() {
		c.Conn.Close()
	}()

	for message := range c.Send {
		w, err := c.Conn.NextWriter(websocket.TextMessage)
		if err != nil {
			logging.Error("WebSocket write error for client %s: %v", c.ID[:8], err)
			return
		}
		w.Write(message)

		n := len(c.Send)
		for i := 0; i < n; i++ {
			w.Write([]byte{'\n'})
			w.Write(<-c.Send)
		}

		if err := w.Close(); err != nil {
			logging.Error("WebSocket close error for client %s: %v", c.ID[:8], err)
			return
		}
	}

	c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
}

// BroadcastMessage sends a message to all connected clients
func (h *Hub) BroadcastMessage(msgType string, payload interface{}) {
	msg := models.WSMessage{
		Type:    msgType,
		Payload: payload,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		logging.Error("Failed to marshal broadcast message type=%s: %v", msgType, err)
		return
	}
	select {
	case h.Broadcast <- data:
	default:
		logging.Warn("Broadcast channel full, dropping message type=%s", msgType)
	}
}

// BroadcastToRoom sends a message to all clients in a specific room
func (h *Hub) BroadcastToRoom(room, msgType string, payload interface{}) {
	msg := models.WSMessage{
		Type:    msgType,
		Payload: payload,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		logging.Error("Failed to marshal room message type=%s room=%s: %v", msgType, room, err)
		return
	}
	select {
	case h.RoomBroadcast <- RoomMessage{Room: room, Message: data}:
	default:
		logging.Warn("Room broadcast channel full, dropping message room=%s type=%s", room, msgType)
	}
}

// BroadcastMatchUpdate sends match state to overlay room
func (h *Hub) BroadcastMatchUpdate(state *models.LiveMatchState) {
	h.BroadcastMessage(models.WSTypeMatchUpdate, state)
}

// BroadcastTimerUpdate sends timer updates
func (h *Hub) BroadcastTimerUpdate(state *models.LiveMatchState) {
	h.BroadcastMessage(models.WSTypeTimerUpdate, state)
}

// BroadcastBracketUpdate notifies bracket changes
func (h *Hub) BroadcastBracketUpdate(bracketID string, data interface{}) {
	h.BroadcastMessage(models.WSTypeBracketUpdate, map[string]interface{}{
		"bracket_id": bracketID,
		"data":       data,
	})
}

// BroadcastScheduleUpdate notifies schedule changes
func (h *Hub) BroadcastScheduleUpdate(eventID string, data interface{}) {
	h.BroadcastMessage(models.WSTypeScheduleUpdate, map[string]interface{}{
		"event_id": eventID,
		"data":     data,
	})
}

// BroadcastScoreUpdate notifies judge score changes
func (h *Hub) BroadcastScoreUpdate(matchID string, scores interface{}) {
	h.BroadcastMessage(models.WSTypeScoreUpdate, map[string]interface{}{
		"match_id": matchID,
		"scores":   scores,
	})
}

// BroadcastCheckInUpdate notifies check-in changes
func (h *Hub) BroadcastCheckInUpdate(botID string, checkIn interface{}) {
	h.BroadcastMessage(models.WSTypeCheckInUpdate, map[string]interface{}{
		"bot_id":   botID,
		"check_in": checkIn,
	})
}
