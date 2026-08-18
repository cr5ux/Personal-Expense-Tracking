package Repo

import (
	"PersonalExpenseTracking/Internal/Model"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type expenseRepository struct {
	db *sqlx.DB
}

type ExpenseRepository interface {
	GetAllExpenses(ctx context.Context, userID string) ([]*Model.Expense, error)
	GetExpenseByID(ctx context.Context, id string) (*Model.Expense, error)
	GetExpenseByDate(ctx context.Context, date string, userID string) ([]*Model.Expense, error)
	GetExpenseByCategory(ctx context.Context, dto Model.ExpenseByCateoryRequestDTO, userID string) ([]*Model.Expense, error)
	GetExpenseByAmount(ctx context.Context, amount float64, userID string) ([]*Model.Expense, error)

	CreateExpense(ctx context.Context, expense *Model.ExpenseCreateDTO, userID string) (Model.Expense, error)

	UpdateExpense(ctx context.Context, expense *Model.Expense) (string, error)
}

func NewExpenseRepository(db *sqlx.DB) ExpenseRepository {
	return &expenseRepository{db: db}
}

func (r *expenseRepository) GetAllExpenses(ctx context.Context, userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense _ User" = $1`

	err := r.db.SelectContext(ctx, &expenses, query, userID)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) GetExpenseByID(ctx context.Context, id string) (*Model.Expense, error) {

	var expense Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_PK_ExpenseID" = $1`

	err := r.db.GetContext(ctx, &expense, query, id)
	if err != nil {
		return nil, err
	}
	return &expense, nil
}

func (r *expenseRepository) GetExpenseByDate(ctx context.Context, date string, userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_Date" >= $1 AND "Expense _ User"=$2`

	err := r.db.SelectContext(ctx, &expenses, query, date, userID)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) GetExpenseByCategory(ctx context.Context, dto Model.ExpenseByCateoryRequestDTO, userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_Category" = $1 AND "Expense _ User"=$2 AND "Expense_Date" >= $3 AND "Expense_Date" <= $4`

	t, err := time.Parse("2006-01-02", dto.Date)
	if err != nil {
		return nil, err
	}

	lastDay := time.Date(
		t.Year(),
		t.Month()+1,
		0,
		0, 0, 0, 0,
		t.Location(),
	)

	err = r.db.SelectContext(ctx, &expenses, query, dto.Category, userID, dto.Date, lastDay.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	return expenses, nil
}

func (r *expenseRepository) GetExpenseByAmount(ctx context.Context, amount float64, userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_Amount" = $1 AND "Expense _ User"=$2`

	err := r.db.SelectContext(ctx, &expenses, query, amount, userID)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) CreateExpense(ctx context.Context, expense *Model.ExpenseCreateDTO, userID string) (Model.Expense, error) {

	query := `INSERT INTO "Expense" ("Expense_PK_ExpenseID","Expense_Amount", "Expense_Category", "Expense_Description", "Expense_Date", "Expense _ User") VALUES ($1, $2, $3, $4, $5, $6) RETURNING "Expense_PK_ExpenseID"`

	ID := uuid.New().String()[:5]
	_, err := r.db.ExecContext(ctx, query, ID, expense.Amount, expense.Category, expense.Description, expense.Date, userID)
	if err != nil {
		return Model.Expense{}, err
	}
	return Model.Expense{
		ExpenseID:   ID,
		Amount:      expense.Amount,
		Category:    expense.Category,
		Description: expense.Description,
		Date:        expense.Date,
		UserID:      userID,
	}, nil
}

func (r *expenseRepository) UpdateExpense(ctx context.Context, expense *Model.Expense) (string, error) {

	query := `UPDATE "Expense" SET "Expense_Amount" = $1, "Expense_Category" = $2, "Expense_Description" = $3, "Expense_Date" = $4 WHERE "Expense_PK_ExpenseID" = $5`

	_, err := r.db.ExecContext(ctx, query, expense.Amount, expense.Category, expense.Description, expense.Date, expense.ExpenseID)

	if err != nil {
		return "", err
	}
	return "Message Expense updated successfully", nil
}
