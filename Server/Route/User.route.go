package Route

import (
	"PersonalExpenseTracking/Handler"
	"PersonalExpenseTracking/Repo"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func userRoutes(rg *gin.RouterGroup, db *sqlx.DB) {

	userRepo := Repo.NewUserRepository(db)
	userHandler := Handler.NewUserHandler(userRepo)

	users := rg.Group("/users")
	{
		users.GET("/:id", userHandler.GetByID)
		users.GET("/ByEmail/:email", userHandler.GetByEmail)
		users.GET("/ByUsername/:username", userHandler.GetByUsername)

		users.POST("/create", userHandler.CreateUser)

		users.PUT("/update", userHandler.UpdateUser)

	}
}
