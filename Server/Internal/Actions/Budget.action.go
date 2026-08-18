package Actions

import (
	"context"

	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
)

type BudgetAction struct {
	repo Repo.BudgetRepository
}

func NewBudgetAction(repo Repo.BudgetRepository) *BudgetAction {
	return &BudgetAction{repo: repo}
}

func (b *BudgetAction) CreateBudget(ctx context.Context, budget *Model.BudgetCreateDTO, userID string) (string, error) {
	return b.repo.CreateBudget(ctx, budget, userID)
}
func (b *BudgetAction) UpdateBudget(ctx context.Context, budget *Model.Budget) (string, error) {
	return b.repo.UpdateBudget(ctx, budget)
}

func (b *BudgetAction) GetBudgetByID(ctx context.Context, id string) (*Model.Budget, error) {
	return b.repo.GetBudgetByID(ctx, id)
}
func (b *BudgetAction) GetBudgetByAmount(ctx context.Context, amount float64, UserID string) ([]*Model.Budget, error) {
	return b.repo.GetBudgetByAmount(ctx, amount, UserID)
}
func (b *BudgetAction) GetBudgetByDate(ctx context.Context, date string, UserID string) ([]*Model.Budget, error) {
	return b.repo.GetBudgetByDate(ctx, date, UserID)
}
func (b *BudgetAction) GetAllBudgets(ctx context.Context, userID string) ([]*Model.Budget, error) {
	return b.repo.GetAllBudgets(ctx, userID)
}
