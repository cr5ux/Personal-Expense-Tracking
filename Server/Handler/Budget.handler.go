package Handler

import (
	"PersonalExpenseTracking/Model"
	"PersonalExpenseTracking/Repo"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BudgetHandler struct {
	repo Repo.BudgetRepository
}

func NewBudgetHandler(repo Repo.BudgetRepository) *BudgetHandler {
	return &BudgetHandler{repo: repo}
}

func (h *BudgetHandler) CreateBudget(c *gin.Context) {

	var budget Model.Budget
	if err := c.ShouldBindJSON(&budget); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := h.repo.CreateBudget(&budget)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *BudgetHandler) UpdateBudget(c *gin.Context) {

	var budget Model.Budget

	if err := c.ShouldBindJSON(&budget); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := h.repo.UpdateBudget(&budget)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *BudgetHandler) GetAllBudgets(c *gin.Context) {

	userID := c.Param("userID")

	budgets, err := h.repo.GetAllBudgets(userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, budgets)

}

func (h *BudgetHandler) GetBudgetByID(c *gin.Context) {

	var budget *Model.Budget

	id := c.Param("id")

	budget, err := h.repo.GetBudgetByID(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, budget)
}

func (h *BudgetHandler) GetBudgetByAmount(c *gin.Context) {

	var budget []*Model.Budget

	amount, err := strconv.ParseFloat(c.Query("amount"), 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.Param("userID")

	budget, err = h.repo.GetBudgetByAmount(amount, userID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, budget)
}

func (h *BudgetHandler) GetBudgetByDate(c *gin.Context) {
	var budget []*Model.Budget

	date := c.Query("date")
	userID := c.Param("userID")

	budget, err := h.repo.GetBudgetByDate(date, userID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, budget)
}
