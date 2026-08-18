package Route

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	config "PersonalExpenseTracking/Internal/Config"
	"PersonalExpenseTracking/Internal/Handler"
	"PersonalExpenseTracking/Internal/Repo"
	"PersonalExpenseTracking/Internal/Services"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type authRoute struct {
	db   *sqlx.DB
	repo Repo.UserRepository
	OIDC *auth.OIDCService
	cfg  *config.Config
}

func authRoutes(rg *gin.RouterGroup, db *sqlx.DB, oidc *auth.OIDCService, cfg *config.Config) {

	repo := Repo.NewUserRepository(db)
	handler := Handler.NewUserHandler(repo)

	session := Repo.NewSessionRepo(db)
	service := Services.NewAuthService(oidc, repo, session, cfg)
	authHandler := Handler.NewAuthHandler(*service)

	auths := rg.Group("/auth")
	{
		auths.POST("/login", handler.Login)
		auths.GET("/me", auth.Middleware(), handler.Me)
		auths.POST("/refresh", handler.RefreshToken)
		auths.POST("/logout", handler.Logout)

		auths.GET("/login", authHandler.Login)
		auths.GET("/callback", authHandler.Callback)
	}

}
