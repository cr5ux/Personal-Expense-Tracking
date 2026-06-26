package Route

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func Setup(db *sqlx.DB) *gin.Engine {
	r := gin.Default()

	users := r.Group("/api")
	{

		userRoutes(users, db)
	}

	category := r.Group("/api")
	{
	 	categoryRoute(category, db)
	}


	return r
}
