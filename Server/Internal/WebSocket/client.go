package WebSocket

import (
	"PersonalExpenseTracking/Internal/Actions"
	"encoding/json"

	"github.com/gorilla/websocket"
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID string

	categoryAction *Actions.CategoryAction
	expenseAction  *Actions.ExpenseAction
	budgetAction   *Actions.BudgetAction
}

// incoming message structure
type Message struct {
	Action string          `json:"action"`
	Data   json.RawMessage `json:"data"`
	ID     string          `json:"id"`
}

// outgoing response structure
type Response struct {
	Action  string `json:"action"`
	Success bool   `json:"success"`
	Data    any    `json:"data"`
	Error   string `json:"error,omitempty"`
}

// ReadPump — reads messages from client
func (c *Client) ReadPump() {

	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		// parse incoming message json to struct
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			c.sendResponse(Response{Action: "error", Error: "invalid message"})
			continue
		}

		// route by action
		c.handleAction(msg)
	}
}

// WritePump — sends messages to client
func (c *Client) WritePump() {
	defer c.conn.Close()

	for message := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
			break
		}
	}
}

func (c *Client) sendResponse(resp Response) {
	data, _ := json.Marshal(resp)
	c.send <- data
}
