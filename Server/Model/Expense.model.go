package Model

type Expense struct {
	ExpenseID   string  `json:"ExpenseID" db:"Expense_PK_ExpenseID"`
	UserID      string  `json:"UserID" db:"Expense_User"`
	Amount      float64 `json:"Amount" db:"Expense_Amount"`
	Date        string  `json:"Date" db:"Expense_Date"`
	Category    string  `json:"Category" db:"Expense_Category"`
	Description string  `json:"Description" db:"Expense_Description"`
}
