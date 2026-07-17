

package Route

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func SetupTest(db *sqlx.DB) *gin.Engine {

	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")

	categoryRoute(api, db)




	return r

}
