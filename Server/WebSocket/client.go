package WebSocket

import (
	"PersonalExpenseTracking/Actions"
	"PersonalExpenseTracking/Model"
	"context"
	"encoding/json"

	"github.com/gorilla/websocket"
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID string

	categoryAction *Actions.CategoryAction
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

func (c *Client) handleAction(msg Message) {

	switch msg.Action {

		case "Category:getAll":
			categories, err := c.categoryAction.GetAll(context.Background())
			if err != nil {
				c.sendResponse(Response{Action: "getAll", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getAll", Success: true, Data: categories})

		case "Category:getByName":

			var category Model.Category
			if err := json.Unmarshal(msg.Data, &category); err != nil {
				c.sendResponse(Response{Action: "getByName", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.categoryAction.GetByName(context.Background(), category.CategoryName)
			if err != nil {
				c.sendResponse(Response{Action: "getByName", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getByName", Success: true, Data: message})

		case "Category:getByID":

			var category Model.Category
			if err := json.Unmarshal(msg.Data, &category); err != nil {
				c.sendResponse(Response{Action: "getByID", Success: false, Error: "invalid data"})
				return
			}
			
			message, err := c.categoryAction.GetByID(context.Background(), category.CategoryID)
			if err != nil {
				c.sendResponse(Response{Action: "getByID", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getByID", Success: true, Data: message})

	default:
		c.sendResponse(Response{Action: "error", Error: "unknown action"})
	}
}
