package Repo

import (
	"PersonalExpenseTracking/Model"

	"github.com/jmoiron/sqlx"
)

type expenseRepository struct {
	db *sqlx.DB
}

type ExpenseRepository interface {
	GetAllExpenses(userID string) ([]*Model.Expense, error)
	GetExpenseByID(id string) (*Model.Expense, error)
	GetExpenseByDate(date string, userID string) ([]*Model.Expense, error)
	GetExpenseByCategory(category string, userID string) ([]*Model.Expense, error)
	GetExpenseByAmount(amount float64, userID string) ([]*Model.Expense, error)

	CreateExpense(expense *Model.Expense) (string, error)

	UpdateExpense(expense *Model.Expense) (string, error)
}

func NewExpenseRepository(db *sqlx.DB) ExpenseRepository {
	return &expenseRepository{db: db}
}

func (r *expenseRepository) GetAllExpenses(userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense _ User" = $1`

	err := r.db.Select(&expenses, query, userID)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) GetExpenseByID(id string) (*Model.Expense, error) {

	var expense Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_PK_ExpenseID" = $1`

	err := r.db.Get(&expense, query, id)
	if err != nil {
		return nil, err
	}
	return &expense, nil
}

func (r *expenseRepository) GetExpenseByDate(date string, userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_Date" = $1 AND "Expense _ User"=$2`

	err := r.db.Select(&expenses, query, date, userID)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) GetExpenseByCategory(category string, userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_Category" = $1 AND "Expense _ User"=$2`

	err := r.db.Select(&expenses, query, category, userID)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) GetExpenseByAmount(amount float64, userID string) ([]*Model.Expense, error) {

	var expenses []*Model.Expense
	query := `SELECT * FROM "Expense" WHERE "Expense_Amount" = $1 AND "Expense _ User"=$2`

	err := r.db.Select(&expenses, query, amount, userID)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) CreateExpense(expense *Model.Expense) (string, error) {

	query := `INSERT INTO "Expense" ("Expense_PK_ExpenseID","Expense_Amount", "Expense_Category", "Expense_Description", "Expense_Date", "Expense _ User") VALUES ($1, $2, $3, $4, $5, $6) RETURNING "Expense_PK_ExpenseID"`

	_, err := r.db.Exec(query, expense.ExpenseID, expense.Amount, expense.Category, expense.Description, expense.Date, expense.UserID)
	if err != nil {
		return "", err
	}
	return "Message Expense added successfully", nil
}

func (r *expenseRepository) UpdateExpense(expense *Model.Expense) (string, error) {

	query := `UPDATE "Expense" SET "Expense_Amount" = $1, "Expense_Category" = $2, "Expense_Description" = $3, "Expense_Date" = $4 WHERE "Expense_PK_ExpenseID" = $5`

	_, err := r.db.Exec(query, expense.Amount, expense.Category, expense.Description, expense.Date, expense.ExpenseID)

	if err != nil {
		return "", err
	}
	return "Message Expense updated successfully", nil
}
