package Route

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	auth "PersonalExpenseTracking/Auth"
	"PersonalExpenseTracking/Handler"
	"PersonalExpenseTracking/Repo"
	"PersonalExpenseTracking/Services"
)

func expenseRoute(rg *gin.RouterGroup, db *sqlx.DB) {

	expenseRepo := Repo.NewExpenseRepository(db)
	expenseService := Services.NewExpenseService(expenseRepo)
	expenseHandler := Handler.NewExpenseHandler(expenseRepo, expenseService)

	expenses := rg.Group("/expenses")
	expenses.Use(auth.Middleware())
	{
		expenses.GET("/:id", expenseHandler.GetByID)
		expenses.GET("/all", expenseHandler.GetAllExpenses)
		expenses.GET("/date", expenseHandler.GetByDate)
		expenses.GET("/category", expenseHandler.GetByCategory)
		expenses.GET("/amount", expenseHandler.GetByAmount)
		expenses.GET("/report", expenseHandler.GetReport)

		expenses.POST("/create", expenseHandler.CreateExpense)

		expenses.PUT("/update", expenseHandler.UpdateExpense)

	}

}
