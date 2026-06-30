package Route

import (
	auth "PersonalExpenseTracking/Auth"
	ws "PersonalExpenseTracking/WebSocket"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func Setup(db *sqlx.DB) *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")

	userRoutes(api, db)
	categoryRoute(api, db)
	expenseRoute(api, db)
	budgetRoutes(api, db)
	authRoutes(api, db)

	hub := ws.NewHub()
	go hub.Run()

	wsHandler := ws.NewWSHandler(hub, db)

	r.GET("/ws", auth.Middleware(), wsHandler.Handle)

	return r

}
