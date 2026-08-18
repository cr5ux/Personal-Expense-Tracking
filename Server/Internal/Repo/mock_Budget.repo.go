package Repo

import (
	"PersonalExpenseTracking/Internal/Model"
	"context"

	"github.com/stretchr/testify/mock"
)

type MockBudgetRepository struct {
	mock.Mock
}

func (m *MockBudgetRepository) CreateBudget(ctx context.Context, budget *Model.BudgetCreateDTO, userID string) (string, error) {
	args := m.Called("CreateBudget", ctx, budget, userID)
	return args.String(0), args.Error(1)
}

func (m *MockBudgetRepository) UpdateBudget(ctx context.Context, budget *Model.Budget) (string, error) {
	args := m.Called("UpdateBudget", ctx, budget)
	return args.String(0), args.Error(1)
}

func (m *MockBudgetRepository) GetAllBudgets(ctx context.Context, userID string) ([]*Model.Budget, error) {
	args := m.Called("GetAllBudgets", ctx, userID)
	return args.Get(0).([]*Model.Budget), args.Error(1)
}

func (m *MockBudgetRepository) GetBudgetByID(ctx context.Context, id string) (*Model.Budget, error) {
	args := m.Called("GetBudgetByID", ctx, id)
	return args.Get(0).(*Model.Budget), args.Error(1)
}

func (m *MockBudgetRepository) GetBudgetByAmount(ctx context.Context, amount float64, userID string) ([]*Model.Budget, error) {
	args := m.Called("GetBudgetByAmount", ctx, amount, userID)
	return args.Get(0).([]*Model.Budget), args.Error(1)
}

func (m *MockBudgetRepository) GetBudgetByDate(ctx context.Context, date string, userID string) ([]*Model.Budget, error) {
	args := m.Called("GetBudgetByDate", ctx, date, userID)
	return args.Get(0).([]*Model.Budget), args.Error(1)
}
func (m *MockBudgetRepository) GetRecentBudget(ctx context.Context, userID string) ([]*Model.Budget, error) {
	args := m.Called("GetRecentBudget", ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Model.Budget), args.Error(1)
}
