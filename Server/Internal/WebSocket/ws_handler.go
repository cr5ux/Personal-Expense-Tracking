package WebSocket

import (
	"PersonalExpenseTracking/Internal/Actions"
	"PersonalExpenseTracking/Internal/Repo"
	"PersonalExpenseTracking/Internal/Services"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jmoiron/sqlx"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WSHandler struct {
	hub            *Hub
	db             *sqlx.DB
	categoryAction *Actions.CategoryAction
	expenseAction  *Actions.ExpenseAction
	budgetAction   *Actions.BudgetAction
}

func NewWSHandler(hub *Hub, db *sqlx.DB) *WSHandler {
	return &WSHandler{hub: hub, db: db}
}

func (h *WSHandler) Handle(c *gin.Context) {

	categoryRepo := Repo.NewCategoryRepository(h.db)
	h.categoryAction = Actions.NewCategoryAction(categoryRepo)

	expenseRepo := Repo.NewExpenseRepository(h.db)
	expenseService := Services.NewExpenseService(expenseRepo,categoryRepo)
	h.expenseAction = Actions.NewExpenseAction(expenseRepo, expenseService)

	budgetRepo := Repo.NewBudgetRepository(h.db)
	h.budgetAction = Actions.NewBudgetAction(budgetRepo)

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// upgrade HTTP → WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not upgrade"})
		return
	}

	// create client
	client := &Client{
		hub:    h.hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: userID.(string),

		categoryAction: h.categoryAction,
		expenseAction:  h.expenseAction,
		budgetAction:   h.budgetAction,
	}

	h.hub.register <- client

	// run read and write in separate goroutines
	go client.ReadPump()
	go client.WritePump()
}
