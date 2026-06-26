package Model

type Expense struct {
	ExpenseID   string  `json:"ExpenseID" db:"Expense_PK_ExpenseID"`
	UserID      string  `json:"UserID" db:"Expense _ User"`
	Amount      float64 `json:"Amount" db:"Expense_Amount"`
	Date        string  `json:"Date" db:"Expense_Date"`
	Category    string  `json:"Category" db:"Expense_Category"`
	Description string  `json:"Description" db:"Expense_Description"`
}

type ExpenseReport struct {
	TotalAmount float64 `json:"TotalAmount"`
	Category    string  `json:"Category"`
	Date        string  `json:"Date"`
}
