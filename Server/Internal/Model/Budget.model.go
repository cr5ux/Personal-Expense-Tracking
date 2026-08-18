package Model

type Budget struct {
	BudgetID string  `json:"BudgetID" db:"Budget_PK_BudgetID"`
	UserID   string  `json:"UserID" db:"Budget_User"`
	SetDate  string  `json:"SetDate" db:"Budget_SetDate"`
	Amount   float64 `json:"Amount" db:"Budget_Amount"`
}

type BudgetCreateDTO struct {
	SetDate string  `json:"SetDate" db:"Budget_SetDate"`
	Amount  float64 `json:"Amount" db:"Budget_Amount"`
}
