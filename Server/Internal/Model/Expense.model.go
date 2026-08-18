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
	TotalMonth map[string]float64 `json:"TotalMonth"`
	TotalYear  map[string]float64 `json:"TotalYear"`
	TotalDay   map[string]float64 `json:"TotalDay"`
	Date       string             `json:"Date"`
}

type ExpenseByCateoryRequestDTO struct {
	Category string `json:"Category"`
	Date     string `json:"Date"`
}

type ExpenseCreateDTO struct {
	Amount      float64 `json:"Amount"`
	Date        string  `json:"Date"`
	Category    string  `json:"Category"`
	Description string  `json:"Description"`
}
