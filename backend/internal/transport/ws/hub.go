package ws

type broadcastMessage struct {
	roomID string
	data   []byte
}

type Hub struct {
	rooms      map[string]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan broadcastMessage
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan broadcastMessage, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			if h.rooms[client.roomID] == nil {
				h.rooms[client.roomID] = make(map[*Client]bool)
			}
			h.rooms[client.roomID][client] = true
		case client := <-h.unregister:
			if h.rooms[client.roomID] != nil {
				if _, ok := h.rooms[client.roomID][client]; ok {
					delete(h.rooms[client.roomID], client)
					close(client.send)
				}
				if len(h.rooms[client.roomID]) == 0 {
					delete(h.rooms, client.roomID)
				}
			}
		case msg := <-h.broadcast:
			for client := range h.rooms[msg.roomID] {
				select {
				case client.send <- msg.data:
				default:
					close(client.send)
					delete(h.rooms[msg.roomID], client)
				}
			}
		}
	}
}

func (h *Hub) Broadcast(roomID string, data []byte) {
	h.broadcast <- broadcastMessage{roomID: roomID, data: data}
}
