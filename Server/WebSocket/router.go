package WebSocket

import (
	auth "PersonalExpenseTracking/Auth"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func Setup(db *sqlx.DB) *gin.Engine {
	r := gin.Default()

	hub := NewHub()
	go hub.Run()

	wsHandler := NewWSHandler(hub, db)

	r.GET("/ws", auth.Middleware(), wsHandler.Handle)

	return r
}
