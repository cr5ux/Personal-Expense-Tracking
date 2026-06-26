package Route

// import (
// 	"github.com/gin-gonic/gin"
// 	"github.com/jmoiron/sqlx"
// )

// func expenseRoute(rg *gin.RouterGroup, db *sqlx.DB)
// {
// 	expenseRepo := Repo.NewExpenseRepository(db)
// 	expenseHandler := Handler.NewExpenseHandler(expenseRepo)

// 	expenses := rg.Group("/expenses")
// 	{
// 		expenses.GET("/:id", expenseHandler.GetByID)
// 		expenses.GET("/ByEmail/:email", expenseHandler.GetByEmail)
// 		expenses.GET("/ByUsername/:username", expenseHandler.GetByUsername)

// 		expenses.POST("/create", expenseHandler.CreateExpense)

// 		expenses.PUT("/update", expenseHandler.UpdateExpense)

// 	}

// }
