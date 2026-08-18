package Route

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	"PersonalExpenseTracking/Internal/Handler"
	"PersonalExpenseTracking/Internal/Repo"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type BudgetRoute struct {
	db   *sqlx.DB
	repo Repo.BudgetRepository
}

func budgetRoutes(rg *gin.RouterGroup, db *sqlx.DB) {

	repo := Repo.NewBudgetRepository(db)
	handler := Handler.NewBudgetHandler(repo)

	budget := rg.Group("/budget")
	budget.Use(auth.Middleware())
	{
		budget.GET("/id/:id", handler.GetBudgetByID)
		budget.GET("/amount", handler.GetBudgetByAmount)
		budget.GET("/date", handler.GetBudgetByDate)
		budget.GET("/all", handler.GetAllBudgets)
		budget.GET("/recent", handler.GetRecentBudget)

		budget.PUT("/update", handler.UpdateBudget)
		budget.POST("/create", handler.CreateBudget)

	}

}
