package Actions

import (
	"PersonalExpenseTracking/Model"
	"PersonalExpenseTracking/Repo"
	"PersonalExpenseTracking/Services"
	"context"
	"log"
)

type ExpenseAction struct {
	repo    Repo.ExpenseRepository
	service Services.ExpenseService
}

func NewExpenseAction(repo Repo.ExpenseRepository, service Services.ExpenseService) *ExpenseAction {

	return &ExpenseAction{repo: repo,service: service}
}



func (e *ExpenseAction) GetAll(ctx context.Context, userID string) ([]*Model.Expense, error) {

	return e.repo.GetAllExpenses(ctx, userID)
}

func (e *ExpenseAction) GetByID(ctx context.Context, id string) (*Model.Expense, error) {

	return e.repo.GetExpenseByID(ctx, id)
}

func (e *ExpenseAction) GetByDate(ctx context.Context, date string, userID string) ([]*Model.Expense, error) {

	return e.repo.GetExpenseByDate(ctx, date, userID)
}

func (e *ExpenseAction) GetByAmount(ctx context.Context, amount float64, userID string) ([]*Model.Expense, error) {

	return e.repo.GetExpenseByAmount(ctx, amount, userID)
}

func (e *ExpenseAction) GetByCategory(ctx context.Context, category string, userID string) ([]*Model.Expense, error) {

	log.Println(category,userID)
	return e.repo.GetExpenseByCategory(ctx, category, userID)
}

func (e *ExpenseAction) GetReport(ctx context.Context, category string, userID string) ([]Model.ExpenseReport, error) {

	return e.service.GetReport(ctx, userID, category)
}

func (e *ExpenseAction) CreateExpense(ctx context.Context, expense *Model.Expense) (string, error) {

	return e.repo.CreateExpense(ctx, expense)
}

func (e *ExpenseAction) UpdateExpense(ctx context.Context, expense *Model.Expense) (string, error) {

	return e.repo.UpdateExpense(ctx, expense)
}
