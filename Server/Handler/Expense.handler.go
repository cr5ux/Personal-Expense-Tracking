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

	ctx := c.Request.Context()

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	expenses, err := h.repo.GetAllExpenses(ctx, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetByID(c *gin.Context) {

	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	ctx := c.Request.Context()

	expense, err := h.repo.GetExpenseByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expense)

}

func (h *expenseHandler) GetByDate(c *gin.Context) {

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	date := c.Query("date")
	ctx := c.Request.Context()

	expenses, err := h.repo.GetExpenseByDate(ctx, date, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetByCategory(c *gin.Context) {

	category := c.Query("category")

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	ctx := c.Request.Context()

	expenses, err := h.repo.GetExpenseByCategory(ctx, category, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetByAmount(c *gin.Context) {

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	amount, err := strconv.ParseFloat(c.Query("amount"), 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx := c.Request.Context()

	expenses, err := h.repo.GetExpenseByAmount(ctx, amount, userID.(string))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

}

func (h *expenseHandler) GetReport(c *gin.Context) {

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	category := c.Query("category")
	ctx := c.Request.Context()

	report, err := h.service.GetReport(ctx, userID.(string), category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, report)

}

func (h *expenseHandler) CreateExpense(c *gin.Context) {

	var expense Model.Expense
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := c.ShouldBindJSON(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	message, err := h.repo.CreateExpense(ctx, &expense)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, message)

}

func (h *expenseHandler) UpdateExpense(c *gin.Context) {

	var expense Model.Expense

	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := c.ShouldBindJSON(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	message, err := h.repo.UpdateExpense(ctx, &expense)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, message)

}
