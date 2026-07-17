package Repo

import (
	model "PersonalExpenseTracking/Internal/Model"
	"context"

	"github.com/stretchr/testify/mock"
)

type MockCategoryRepository struct {
	mock.Mock
}

func (m *MockCategoryRepository) GetByID(ctx context.Context, id string) (*model.Category, error) {

	args := m.Called("GetByID", ctx, id)
	return args.Get(0).(*model.Category), args.Error(1)
}

func (m *MockCategoryRepository) GetByName(ctx context.Context, name string) (*model.Category, error) {
	args := m.Called("GetByName", ctx, name)
	return args.Get(0).(*model.Category), args.Error(1)
}

func (m *MockCategoryRepository) GetAll(ctx context.Context) ([]*model.Category, error) {
	args := m.Called("GetAll", ctx)
	return args.Get(0).([]*model.Category), args.Error(1)
}
