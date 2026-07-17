package Route

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	"PersonalExpenseTracking/Internal/Handler"
	"PersonalExpenseTracking/Internal/Repo"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func userRoutes(rg *gin.RouterGroup, db *sqlx.DB) {

	userRepo := Repo.NewUserRepository(db)
	userHandler := Handler.NewUserHandler(userRepo)

	users := rg.Group("/users")

	users.POST("/create", userHandler.CreateUser)

	users.Use(auth.Middleware())
	{
		users.GET("/", userHandler.GetByID)
		users.GET("/ByEmail/:email", userHandler.GetByEmail)
		users.GET("/ByUsername/:username", userHandler.GetByUsername)

		users.PUT("/update", userHandler.UpdateUser)

	}
}
