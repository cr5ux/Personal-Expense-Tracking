package WebSocket

type Hub struct {
	clients    map[*Client]bool // all connected clients
	broadcast  chan []byte      // messages to send to all
	register   chan *Client     // new client connecting
	unregister chan *Client     // client disconnecting
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),

		
	}
}

func (h *Hub) Run() {
	for {
		select {
            case client := <-h.register:
                h.clients[client] = true

            case client := <-h.unregister:
                if _, ok := h.clients[client]; ok {
                    delete(h.clients, client)
                    close(client.send)
                }

            case message := <-h.broadcast:
                // send to all connected clients
                for client := range h.clients {
                    client.send <- message
                }
		}
	}
}
