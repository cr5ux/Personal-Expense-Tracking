package Handler

import (
	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"PersonalExpenseTracking/Internal/Services"
	"log"

	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type expenseHandler struct {
	repo    Repo.ExpenseRepository
	service Services.ExpenseService

	expenseChange chan Model.Expense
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
	date := c.Query("date")

	var dto Model.ExpenseByCateoryRequestDTO
	dto.Category = category
	dto.Date = date

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	ctx := c.Request.Context()

	expenses, err := h.repo.GetExpenseByCategory(ctx, dto, userID.(string))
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
	ctx := c.Request.Context()

	report, err := h.service.GetReport(ctx, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")

	c.SSEvent("report", report)
	c.Writer.Flush()

	h.expenseChange = make(chan Model.Expense)

	for {
		select {
		case expense := <-h.expenseChange:
			log.Default().Println(expense)
			_, exists := c.Get("userID")
			if !exists {
				c.SSEvent("error", "unauthorized")
				c.Writer.Flush()
				return
			}
			if expense.ExpenseID != "" {
				c.SSEvent("Report", expense)
				c.Writer.Flush()
			}
		}
	}
}

func (h *expenseHandler) CreateExpense(c *gin.Context) {

	var expense Model.ExpenseCreateDTO
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := c.ShouldBindJSON(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	expenses, err := h.repo.CreateExpense(ctx, &expense, userID.(string))
	if err != nil {
		log.Default().Println("error", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, expenses)

	select {
	case h.expenseChange <- Model.Expense{
		ExpenseID:   expenses.ExpenseID,
		Amount:      expenses.Amount,
		Category:    expenses.Category,
		Description: expenses.Description,
		Date:        expenses.Date,
		UserID:      userID.(string),
	}:
	default:
	}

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

	select {
	case h.expenseChange <- expense:
	default:
	}

}

/*


	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")

	timer := time.NewTicker(10 * time.Second)
	defer timer.Stop()

	done := make(chan bool)
	var PreviousReport Model.ExpenseReport

	for {
		select {
		case <-timer.C:

			userID, exists := c.Get("userID")
			if !exists {
				c.SSEvent("error", "unauthorized")
				c.Writer.Flush()
				done <- true
				return
			}
			ctx := c.Request.Context()

			report, err := h.service.GetReport(ctx, userID.(string))
			if err != nil {
				c.SSEvent("error", err.Error())
				c.Writer.Flush()
				done <- true
				return
			}

			if reflect.DeepEqual(PreviousReport, report) {
				continue
			}

			PreviousReport = report
			c.SSEvent("report", report)
			c.Writer.Flush()

		case <-done:
			c.Writer.Flush()
			return
		}
	}

*/
