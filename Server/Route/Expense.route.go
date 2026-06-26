package Route

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"PersonalExpenseTracking/Handler"
	"PersonalExpenseTracking/Repo"
	"PersonalExpenseTracking/Services"
)

func expenseRoute(rg *gin.RouterGroup, db *sqlx.DB) {

	expenseRepo := Repo.NewExpenseRepository(db)
	expenseService := Services.NewExpenseService(expenseRepo)
	expenseHandler := Handler.NewExpenseHandler(expenseRepo, expenseService)

	expenses := rg.Group("/expenses")
	{
		expenses.GET("/:id", expenseHandler.GetByID)
		expenses.GET("/all/:userID", expenseHandler.GetAllExpenses)
		expenses.GET("/date/:userID", expenseHandler.GetByDate)
		expenses.GET("/category/:userID", expenseHandler.GetByCategory)
		expenses.GET("/amount/:userID", expenseHandler.GetByAmount)
		expenses.GET("/report/:userID", expenseHandler.GetReport)

		expenses.POST("/create", expenseHandler.CreateExpense)

		expenses.PUT("/update", expenseHandler.UpdateExpense)

	}

}
