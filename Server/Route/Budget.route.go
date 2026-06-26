package Route

import (
	"PersonalExpenseTracking/Handler"
	"PersonalExpenseTracking/Repo"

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
	{
		budget.GET("/id/:id", handler.GetBudgetByID)
		budget.GET("/amount/:userID", handler.GetBudgetByAmount)
		budget.GET("/date/:userID", handler.GetBudgetByDate)
		budget.GET("/all/:userID", handler.GetAllBudgets)

		budget.PUT("/update", handler.UpdateBudget)
		budget.POST("/create", handler.CreateBudget)

	}

}
