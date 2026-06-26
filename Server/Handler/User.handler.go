package Handler

import (
	model "PersonalExpenseTracking/Model"
	"PersonalExpenseTracking/Repo"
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

	var user model.User

	if err := context.ShouldBindJSON(&user); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := handler.repo.CreateUser(&user)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": message})

}

func (handler *UserHandler) GetByID(context *gin.Context) {

	id := context.Param("id")

	user, err := handler.repo.GetUserByID(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, user)
}

func (handler *UserHandler) GetByEmail(context *gin.Context) {

	email := context.Param("email")

	user, err := handler.repo.GetUserByEmail(email)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, user)
}
func (handler *UserHandler) GetByUsername(context *gin.Context) {

	username := context.Param("username")

	user, err := handler.repo.GetUserByUsername(username)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, user)
}

func (handler *UserHandler) UpdateUser(context *gin.Context) {
	var user model.User

	if err := context.ShouldBindJSON(&user); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := handler.repo.UpdateUser(&user)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": message})

}
