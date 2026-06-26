package Repo

import (
	"PersonalExpenseTracking/Model"

	"github.com/jmoiron/sqlx"
)

type budgetRepository struct {
	db *sqlx.DB
}

type BudgetRepository interface {
	CreateBudget(budget *Model.Budget) (string, error)
	UpdateBudget(budget *Model.Budget) (string, error)

	GetBudgetByID(id string) (*Model.Budget, error)
	GetBudgetByAmount(amount float64, UserID string) ([]*Model.Budget, error)
	GetBudgetByDate(date string, UserID string) ([]*Model.Budget, error)
	GetAllBudgets(userID string) ([]*Model.Budget, error)
}

func NewBudgetRepository(db *sqlx.DB) BudgetRepository {
	return &budgetRepository{db: db}
}

func (r *budgetRepository) GetBudgetByID(id string) (*Model.Budget, error) {

	var budget Model.Budget
	query := `SELECT * FROM "Budget" WHERE "Budget_PK_BudgetID" = $1`

	err := r.db.Get(&budget, query, id)
	if err != nil {
		return nil, err
	}
	return &budget, nil

}

func (r *budgetRepository) GetBudgetByAmount(amount float64, UserID string) ([]*Model.Budget, error) {

	var budgets []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_Amount" = $1 AND "Budget_User" = $2`
	err := r.db.Select(&budgets, query, amount, UserID)

	if err != nil {
		return nil, err
	}
	return budgets, nil

}

func (r *budgetRepository) GetBudgetByDate(date string, UserID string) ([]*Model.Budget, error) {

	var budget []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_SetDate" = $1 AND "Budget_User" = $2`
	err := r.db.Select(&budget, query, date, UserID)

	if err != nil {
		return nil, err
	}
	return budget, nil

}

func (r *budgetRepository) GetAllBudgets(userID string) ([]*Model.Budget, error) {

	var budget []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_User" = $1`
	err := r.db.Select(&budget, query, userID)

	if err != nil {
		return nil, err
	}
	return budget, nil

}
func (r *budgetRepository) GetRecentBudget(userID string) ([]*Model.Budget, error) {

	var budget []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_User" = $1 ORDER BY "Budget_SetDate" DESC LIMIT 1`
	err := r.db.Select(&budget, query, userID)

	if err != nil {
		return nil, err
	}
	return budget, nil

}

func (r *budgetRepository) CreateBudget(budget *Model.Budget) (string, error) {

	query := `INSERT INTO "Budget" ("Budget_PK_BudgetID", "Budget_User", "Budget_SetDate", "Budget_Amount") VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, budget.BudgetID, budget.UserID, budget.SetDate, budget.Amount)

	if err != nil {
		return "Error creating budget", err
	}
	return "Budget created successfully", nil

}

func (r *budgetRepository) UpdateBudget(budget *Model.Budget) (string, error) {

	query := `UPDATE "Budget" SET "Budget_Amount" = $1 WHERE "Budget_PK_BudgetID" = $2`
	_, err := r.db.Exec(query, budget.Amount, budget.BudgetID)

	if err != nil {
		return "Error updating budget", err
	}
	return "Budget updated successfully", nil

}
