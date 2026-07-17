package Repo

import (
	"PersonalExpenseTracking/Internal/Model"
	"context"

	"github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) CreateUser(ctx context.Context, user *Model.User) (string, error) {
	args := m.Called("CreateUser", ctx, user)
	return args.String(0), args.Error(1)
}

func (m *MockUserRepository) UpdateUser(ctx context.Context, user *Model.User) (string, error) {
	args := m.Called("UpdateUser", ctx, user)
	return args.String(0), args.Error(1)
}

func (m *MockUserRepository) GetUserByID(ctx context.Context, id string) (*Model.User, error) {
	args := m.Called("GetUserByID", ctx, id)
	return args.Get(0).(*Model.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByEmail(ctx context.Context, email string) (*Model.User, error) {
	args := m.Called("GetUserByEmail", ctx, email)
	return args.Get(0).(*Model.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByUsername(ctx context.Context, username string) (*Model.User, error) {
	args := m.Called("GetUserByUsername", ctx, username)
	return args.Get(0).(*Model.User), args.Error(1)
}

func (m *MockUserRepository) Login(ctx context.Context, username, password string) (string, error) {
	args := m.Called("Login", ctx, username, password)
	return args.String(0), args.Error(1)
}
