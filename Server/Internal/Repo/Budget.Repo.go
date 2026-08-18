package Repo

import (
	"PersonalExpenseTracking/Internal/Model"
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type budgetRepository struct {
	db *sqlx.DB
}

type BudgetRepository interface {
	CreateBudget(ctx context.Context, budget *Model.BudgetCreateDTO, userID string) (string, error)
	UpdateBudget(ctx context.Context, budget *Model.Budget) (string, error)

	GetBudgetByID(ctx context.Context, id string) (*Model.Budget, error)
	GetBudgetByAmount(ctx context.Context, amount float64, UserID string) ([]*Model.Budget, error)
	GetBudgetByDate(ctx context.Context, date string, UserID string) ([]*Model.Budget, error)
	GetAllBudgets(ctx context.Context, userID string) ([]*Model.Budget, error)
	GetRecentBudget(ctx context.Context, userID string) ([]*Model.Budget, error)
}

func NewBudgetRepository(db *sqlx.DB) BudgetRepository {
	return &budgetRepository{db: db}
}

func (r *budgetRepository) GetBudgetByID(ctx context.Context, id string) (*Model.Budget, error) {

	var budget Model.Budget
	query := `SELECT * FROM "Budget" WHERE "Budget_PK_BudgetID" = $1`

	err := r.db.GetContext(ctx, &budget, query, id)
	if err != nil {
		return nil, err
	}
	return &budget, nil

}

func (r *budgetRepository) GetBudgetByAmount(ctx context.Context, amount float64, UserID string) ([]*Model.Budget, error) {

	var budgets []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_Amount" = $1 AND "Budget_User" = $2`
	err := r.db.SelectContext(ctx, &budgets, query, amount, UserID)

	if err != nil {
		return nil, err
	}
	return budgets, nil

}

func (r *budgetRepository) GetBudgetByDate(ctx context.Context, date string, UserID string) ([]*Model.Budget, error) {

	var budget []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_SetDate" = $1 AND "Budget_User" = $2`
	err := r.db.SelectContext(ctx, &budget, query, date, UserID)

	if err != nil {
		return nil, err
	}
	return budget, nil

}

func (r *budgetRepository) GetAllBudgets(ctx context.Context, userID string) ([]*Model.Budget, error) {

	var budget []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_User" = $1`
	err := r.db.SelectContext(ctx, &budget, query, userID)

	if err != nil {
		return nil, err
	}
	return budget, nil

}
func (r *budgetRepository) GetRecentBudget(ctx context.Context, userID string) ([]*Model.Budget, error) {

	var budget []*Model.Budget

	query := `SELECT * FROM "Budget" WHERE "Budget_User" = $1 ORDER BY "Budget_SetDate" DESC LIMIT 1`
	err := r.db.SelectContext(ctx, &budget, query, userID)

	if err != nil {
		return nil, err
	}
	return budget, nil

}

func (r *budgetRepository) CreateBudget(ctx context.Context, budget *Model.BudgetCreateDTO, userID string) (string, error) {

	query := `INSERT INTO "Budget" ("Budget_PK_BudgetID", "Budget_User", "Budget_SetDate", "Budget_Amount") VALUES ($1, $2, $3, $4)`
	ID := uuid.New().String()[:5]
	_, err := r.db.ExecContext(ctx, query, ID, userID, budget.SetDate, budget.Amount)

	if err != nil {
		return "Error creating budget", err
	}
	return "Budget created successfully", nil

}

func (r *budgetRepository) UpdateBudget(ctx context.Context, budget *Model.Budget) (string, error) {

	query := `UPDATE "Budget" SET "Budget_Amount" = $1 WHERE "Budget_PK_BudgetID" = $2`
	_, err := r.db.ExecContext(ctx, query, budget.Amount, budget.BudgetID)

	if err != nil {
		return "Error updating budget", err
	}
	return "Budget updated successfully", nil

}
