package Repo

import (
	model "PersonalExpenseTracking/internal/Model"
	"context"

	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) (string, error)

	GetUserByID(ctx context.Context, id string) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByUsername(ctx context.Context, username string) (*model.User, error)

	UpdateUser(ctx context.Context, user *model.User) (string, error)

	Login(ctx context.Context, username, password string) (string, error)
}

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(database *sqlx.DB) UserRepository {
	return &userRepository{
		db: database,
	}
}

func (r *userRepository) CreateUser(ctx context.Context, user *model.User) (string, error) {

	var message string

	query := `INSERT INTO "Users" ("Users_PK_UserID","Full_Name", "Email", "Username", "Password") VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(ctx, query, user.UserID, user.FullName, user.Email, user.Username, user.Password)
	if err != nil {
		return "Error creating record", err
	}

	message = "User created successfully"

	return message, nil
}

func (r *userRepository) GetUserByID(ctx context.Context, id string) (*model.User, error) {

	var users []model.User
	query := `SELECT * FROM "Users" WHERE "Users_PK_UserID" = $1`

	err := r.db.SelectContext(ctx, &users, query, id)

	if err != nil {
		return nil, err
	}

	return &users[0], nil
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {

	var users []model.User
	query := `SELECT * FROM "Users" WHERE "Email" = $1`

	err := r.db.SelectContext(ctx, &users, query, email)

	if err != nil {
		return nil, err
	}

	return &users[0], nil
}

func (r *userRepository) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {

	var users []model.User
	query := `SELECT * FROM "Users" WHERE "Username" = $1`

	err := r.db.SelectContext(ctx, &users, query, username)

	if err != nil {
		return nil, err
	}

	return &users[0], nil
}

func (r *userRepository) UpdateUser(ctx context.Context, user *model.User) (string, error) {

	var message string

	query := `UPDATE "Users" SET "Full_Name" = $1, "Email" = $2, "Username" = $3, "Password" = $4 WHERE "Users_PK_UserID" = $5`

	_, err := r.db.ExecContext(ctx, query, user.FullName, user.Email, user.Username, user.Password, user.UserID)
	if err != nil {
		return "Error updating record", err
	}

	message = "User updated successfully"

	return message, nil
}

func (r *userRepository) Login(ctx context.Context, username, password string) (string, error) {

	query := `SELECT "Users_PK_UserID" FROM "Users" WHERE "Username" = $1 AND "Password" = $2`

	var UserID []string
	err := r.db.SelectContext(ctx, &UserID, query, username, password)
	if err != nil {
		return "Error logging in", err
	}

	return UserID[0], nil
}
