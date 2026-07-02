package Route

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	auth "PersonalExpenseTracking/internal/Auth"
	"PersonalExpenseTracking/internal/Handler"
	"PersonalExpenseTracking/internal/Repo"
)

func categoryRoute(rg *gin.RouterGroup, db *sqlx.DB) {

	categoryRepo := Repo.NewCategoryRepository(db)
	categoryHandler := Handler.NewCategoryHandler(categoryRepo)

	category := rg.Group("/category")
	category.Use(auth.Middleware())
	{
		category.GET("/ByID/:id", categoryHandler.GetByID)
		category.GET("/ByName/:name", categoryHandler.GetByName)
		category.GET("/", categoryHandler.GetAll)

	}

}
