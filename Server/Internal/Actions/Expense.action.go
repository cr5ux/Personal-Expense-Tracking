package Actions

import (
	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"PersonalExpenseTracking/Internal/Services"
	"context"
	"log"
	"time"
)

type ExpenseAction struct {
	repo    Repo.ExpenseRepository
	service Services.ExpenseService
}

func NewExpenseAction(repo Repo.ExpenseRepository, service Services.ExpenseService) *ExpenseAction {

	return &ExpenseAction{repo: repo, service: service}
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

	log.Println(category, userID)
	request := Model.ExpenseByCateoryRequestDTO{
		Category: category,
		Date:     time.Now().Format("2006-01-02T00:00:00Z"),
	}
	return e.repo.GetExpenseByCategory(ctx, request, userID)
}

func (e *ExpenseAction) GetReport(ctx context.Context, userID string) (Model.ExpenseReport, error) {

	return e.service.GetReport(ctx, userID)
}

func (e *ExpenseAction) CreateExpense(ctx context.Context, expense *Model.ExpenseCreateDTO, userID string) (Model.Expense, error) {

	return e.repo.CreateExpense(ctx, expense, userID)
}

func (e *ExpenseAction) UpdateExpense(ctx context.Context, expense *Model.Expense) (string, error) {

	return e.repo.UpdateExpense(ctx, expense)
}
