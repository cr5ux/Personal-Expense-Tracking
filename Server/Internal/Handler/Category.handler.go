package Handler

import (
	"PersonalExpenseTracking/Internal/Repo"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	repo Repo.CategoryRepository
}

func NewCategoryHandler(repo Repo.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{repo}
}

func (handler *CategoryHandler) GetByID(context *gin.Context) {

	id := context.Param("id")
	ctx := context.Request.Context()

	_, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	category, err := handler.repo.GetByID(ctx, id)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, category)

}

func (handler *CategoryHandler) GetByName(context *gin.Context) {

	name := context.Param("name")
	ctx := context.Request.Context()

	_, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	category, err := handler.repo.GetByName(ctx, name)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, category)
}

func (handler *CategoryHandler) GetAll(context *gin.Context) {

	ctx := context.Request.Context()

	_, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	categories, err := handler.repo.GetAll(ctx)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, categories)
}
