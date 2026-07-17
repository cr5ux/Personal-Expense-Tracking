package Route

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	config "PersonalExpenseTracking/Internal/Config"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func Setup(db *sqlx.DB, oidc *auth.OIDCService, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")

	userRoutes(api, db)
	categoryRoute(api, db)
	expenseRoute(api, db)
	budgetRoutes(api, db)
	authRoutes(api, db, oidc, cfg)

	// hub := ws.NewHub()
	// go hub.Run()

	// wsHandler := ws.NewWSHandler(hub, db)

	// r.GET("/ws", auth.Middleware(), wsHandler.Handle)

	return r

}
