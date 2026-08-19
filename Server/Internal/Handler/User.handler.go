package Handler

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	model "PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	repo Repo.UserRepository
}

func NewUserHandler(repo Repo.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (handler *UserHandler) CreateUser(context *gin.Context) {

	var user model.UserCreateDTO

	if err := context.ShouldBindJSON(&user); err != nil {
		log.Default().Println("error", err)
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Request.Context()
	message, err := handler.repo.CreateUser(ctx, &user)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": message})

}

func (handler *UserHandler) GetByID(context *gin.Context) {

	userID, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := userID
	ctx := context.Request.Context()

	user, err := handler.repo.GetUserByID(ctx, id.(string))
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, user)
}

func (handler *UserHandler) GetByEmail(context *gin.Context) {

	email := context.Param("email")

	_, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ctx := context.Request.Context()
	user, err := handler.repo.GetUserByEmail(ctx, email)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, user)
}
func (handler *UserHandler) GetByUsername(context *gin.Context) {

	username := context.Param("username")

	_, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	ctx := context.Request.Context()

	user, err := handler.repo.GetUserByUsername(ctx, username)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, user)
}

func (handler *UserHandler) UpdateUser(context *gin.Context) {

	var user model.User

	_, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	ctx := context.Request.Context()
	if err := context.ShouldBindJSON(&user); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := handler.repo.UpdateUser(ctx, &user)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": message})

}

func (handler *UserHandler) Login(context *gin.Context) {

	username := context.Query("username")
	password := context.Query("password")
	ctx := context.Request.Context()

	userID, err := handler.repo.Login(ctx, username, password)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if userID != "" {
		accessToken, err := auth.CreateAccessToken(&auth.JWTClaims{
			UserID: userID,
			Email:  "",
			Role:   []string{},
		})
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		refreshToken, err := auth.CreateRefreshToken(&auth.JWTClaims{
			UserID: userID,
			Email:  "",
			Role:   []string{},
		})
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		context.SetCookie("accessToken", accessToken, 60*15, "/", "", false, true)
		context.SetCookie("refreshToken", refreshToken, 60*60*24*7, "/", "", false, true)
		context.JSON(http.StatusOK, gin.H{"Message": "Successful"})
	}

}

func (handler *UserHandler) Me(context *gin.Context) {

	userID, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := userID
	ctx := context.Request.Context()

	user, err := handler.repo.GetUserByID(ctx, id.(string))
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, user)
}

func (handler *UserHandler) RefreshToken(context *gin.Context) {

	// token := context.Query("refreshToken")
	token, err := context.Cookie("refreshToken")
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		log.Default().Println("invalid", err)
		return
	}

	claims, err := auth.ValidateRefreshToken(token)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	AccessToken, err := auth.CreateAccessToken(&auth.JWTClaims{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	})
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// context.JSON(http.StatusOK, gin.H{"accessToken": AccessToken})

	context.SetCookie("accessToken", AccessToken, 60*15, "/", "", false, true)
	context.SetCookie("refreshToken", token, 60*60*24*7, "/", "", false, true)

	context.JSON(http.StatusOK, gin.H{"Message": "Successful"})

}

func (handler *UserHandler) Logout(context *gin.Context) {

	context.SetCookie("accessToken", "", -1, "/", "", false, true)
	context.SetCookie("refreshToken", "", -1, "/", "", false, true)
	context.JSON(http.StatusOK, gin.H{"Message": "Successful"})
}
