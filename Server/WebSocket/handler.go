package WebSocket

import (
	"PersonalExpenseTracking/Model"
	"context"
	"encoding/json"
	"log"
)

func (c *Client) handleAction(msg Message) {

	switch msg.Action {
		//Category
		case "Category:getAll":
			categories, err := c.categoryAction.GetAll(context.Background())
			if err != nil {
				c.sendResponse(Response{Action: "getAll", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getAll", Success: true, Data: categories})

		case "Category:getByName":

			var category Model.Category
			if err := json.Unmarshal(msg.Data, &category); err != nil {
				c.sendResponse(Response{Action: "getByName", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.categoryAction.GetByName(context.Background(), category.CategoryName)
			if err != nil {
				c.sendResponse(Response{Action: "getByName", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getByName", Success: true, Data: message})

		case "Category:getByID":

			var category Model.Category
			if err := json.Unmarshal(msg.Data, &category); err != nil {
				c.sendResponse(Response{Action: "getByID", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.categoryAction.GetByID(context.Background(), category.CategoryID)
			if err != nil {
				c.sendResponse(Response{Action: "getByID", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getByID", Success: true, Data: message})
		 // Expense 
		case "Expense:getByID":

			var expense Model.Expense

			if err := json.Unmarshal(msg.Data, &expense); err != nil {
				c.sendResponse(Response{Action: "Expense:getByID", Success: false, Error: "invalid data"})
				return
			}
			message, err := c.expenseAction.GetByID(context.Background(), expense.ExpenseID)
			if err != nil {
				c.sendResponse(Response{Action: "Expense:getByID", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "Expense:getByID", Success: true, Data: message})

		case "Expense:getAll":

			message, err := c.expenseAction.GetAll(context.Background(), c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "Expense:getAll", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "Expense:getAll", Success: true, Data: message})

		case "Expense:getByDate":

			var expense Model.Expense

			if err := json.Unmarshal(msg.Data, &expense); err != nil {
				c.sendResponse(Response{Action: "getByDate", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.expenseAction.GetByDate(context.Background(), expense.Date, c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "getByDate", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getByDate", Success: true, Data: message})

		case "Expense:getByCategory":

			var expense Model.Expense

			if err := json.Unmarshal(msg.Data, &expense); err != nil {
				c.sendResponse(Response{Action: "getByCategory", Success: false, Error: "invalid data"})
				return
			}

			log.Println(expense.Category)

			message, err := c.expenseAction.GetByCategory(context.Background(), expense.Category, c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "getByCategory", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getByCategory", Success: true, Data: message})

		case "Expense:getByAmpunt":

			var expense Model.Expense

			if err := json.Unmarshal(msg.Data, &expense); err != nil {
				c.sendResponse(Response{Action: "getByAmount", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.expenseAction.GetByAmount(context.Background(), expense.Amount, c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "getByAmount", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getByAmount", Success: true, Data: message})

		case "Expense:getReport":

			var expense Model.Expense

			if err := json.Unmarshal(msg.Data, &expense); err != nil {
				c.sendResponse(Response{Action: "getReport", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.expenseAction.GetReport(context.Background(), expense.Category, c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "getReport", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getReport", Success: true, Data: message})

		case "Expense:create":

			var expense *Model.Expense

			if err := json.Unmarshal(msg.Data, &expense); err != nil {
				c.sendResponse(Response{Action: "CreateExpense", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.expenseAction.CreateExpense(context.Background(), expense)
			if err != nil {
				c.sendResponse(Response{Action: "CreateExpense", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "CreateExpense", Success: true, Data: message})

		case "Expense:update":

			var expense *Model.Expense

			if err := json.Unmarshal(msg.Data, &expense); err != nil {
				c.sendResponse(Response{Action: "updateExpense", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.expenseAction.UpdateExpense(context.Background(), expense)
			if err != nil {
				c.sendResponse(Response{Action: "UpdateExpense", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "UpdateExpense", Success: true, Data: message})
		//Budget
		
		case "Budget:create":

			var budget *Model.Budget

			if err := json.Unmarshal(msg.Data, &budget); err != nil {
				c.sendResponse(Response{Action: "CreateBudget", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.budgetAction.CreateBudget(context.Background(), budget)
			if err != nil {
				c.sendResponse(Response{Action: "CreateBudget", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "CreateBudget", Success: true, Data: message})

		case "Budget:update":

			var budget *Model.Budget

			if err := json.Unmarshal(msg.Data, &budget); err != nil {
				c.sendResponse(Response{Action: "updateBudget", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.budgetAction.UpdateBudget(context.Background(), budget)
			if err != nil {
				c.sendResponse(Response{Action: "UpdateBudget", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "UpdateBudget", Success: true, Data: message})

		case "Budget:getByID":

			var budget *Model.Budget

			if err := json.Unmarshal(msg.Data, &budget); err != nil {
				c.sendResponse(Response{Action: "getBudgetByID", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.budgetAction.GetBudgetByID(context.Background(), budget.BudgetID)
			if err != nil {
				c.sendResponse(Response{Action: "getBudgetByID", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getBudgetByID", Success: true, Data: message})

		case "Budget:getByAmount":

			var budget *Model.Budget

			if err := json.Unmarshal(msg.Data, &budget); err != nil {
				c.sendResponse(Response{Action: "getBudgetByAmount", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.budgetAction.GetBudgetByAmount(context.Background(), budget.Amount, c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "getBudgetByAmount", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getBudgetByAmount", Success: true, Data: message})

		case "Budget:getByDate":

			var budget *Model.Budget

			if err := json.Unmarshal(msg.Data, &budget); err != nil {
				c.sendResponse(Response{Action: "getBudgetByDate", Success: false, Error: "invalid data"})
				return
			}

			message, err := c.budgetAction.GetBudgetByDate(context.Background(), budget.SetDate, c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "getBudgetByDate", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getBudgetByDate", Success: true, Data: message})

		case "Budget:getAll":

			message, err := c.budgetAction.GetAllBudgets(context.Background(), c.userID)
			if err != nil {
				c.sendResponse(Response{Action: "getAllBudgets", Success: false, Error: err.Error()})
				return
			}
			c.sendResponse(Response{Action: "getAllBudgets", Success: true, Data: message})
	default:
		c.sendResponse(Response{Action: "error", Error: "unknown action"})
	}
}
