package Route

import (
	"PersonalExpenseTracking/internal/Handler"
	"PersonalExpenseTracking/internal/Repo"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type authRoute struct {
	db   *sqlx.DB
	repo Repo.UserRepository
}

func authRoutes(rg *gin.RouterGroup, db *sqlx.DB) {

	repo := Repo.NewUserRepository(db)
	handler := Handler.NewUserHandler(repo)

	auths := rg.Group("/auth")
	{
		auths.POST("/login", handler.Login)
		auths.POST("/refresh", handler.RefreshToken)
		auths.POST("/logout", handler.Logout)
	}

}
