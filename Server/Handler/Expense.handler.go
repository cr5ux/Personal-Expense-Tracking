package Handler

import (
	"PersonalExpenseTracking/Model"
	"PersonalExpenseTracking/Repo"
	"PersonalExpenseTracking/Services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type expenseHandler struct {
	repo    Repo.ExpenseRepository
	service Services.ExpenseService
}

type ExpenseHandler interface {
	GetAllExpenses(c *gin.Context)
	GetByID(c *gin.Context)
	GetByDate(c *gin.Context)
	GetByCategory(c *gin.Context)
	GetByAmount(c *gin.Context)
	GetReport(c *gin.Context)

	CreateExpense(c *gin.Context)

	UpdateExpense(c *gin.Context)
}

func NewExpenseHandler(repo Repo.ExpenseRepository, service Services.ExpenseService) ExpenseHandler {
	return &expenseHandler{repo: repo, service: service}
}

func (h *expenseHandler) GetAllExpenses(c *gin.Context) {

	userID := c.Param("userID")

	expenses, err := h.repo.GetAllExpenses(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetByID(c *gin.Context) {

	id := c.Param("id")

	expense, err := h.repo.GetExpenseByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expense)

}

func (h *expenseHandler) GetByDate(c *gin.Context) {

	date := c.Query("date")
	userID := c.Param("userID")

	expenses, err := h.repo.GetExpenseByDate(date, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetByCategory(c *gin.Context) {

	category := c.Query("category")
	userID := c.Param("userID")

	expenses, err := h.repo.GetExpenseByCategory(category, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetByAmount(c *gin.Context) {

	amount, err := strconv.ParseFloat(c.Query("amount"), 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	userID := c.Param("userID")

	expenses, err := h.repo.GetExpenseByAmount(amount, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetReport(c *gin.Context) {

	userID := c.Param("userID")
	category := c.Query("category")

	report, err := h.service.GetReport(userID, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, report)

}

func (h *expenseHandler) CreateExpense(c *gin.Context) {

	var expense Model.Expense

	if err := c.ShouldBindJSON(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := h.repo.CreateExpense(&expense)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, message)

}

func (h *expenseHandler) UpdateExpense(c *gin.Context) {

	var expense Model.Expense

	if err := c.ShouldBindJSON(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := h.repo.UpdateExpense(&expense)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, message)

}
