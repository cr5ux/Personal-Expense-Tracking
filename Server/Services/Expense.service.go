package Services

import (
	"PersonalExpenseTracking/Model"
	"PersonalExpenseTracking/Repo"
	"context"
	"time"
)

type expenseServices struct {
	repo Repo.ExpenseRepository
}

type ExpenseService interface {
	GetReport(ctx context.Context, userID string, category string) ([]Model.ExpenseReport, error)
}

func NewExpenseService(repo Repo.ExpenseRepository) ExpenseService {
	return &expenseServices{repo: repo}
}

// Per month, per Day, Per Year
func (s *expenseServices) GetReport(ctx context.Context, userID string, category string) ([]Model.ExpenseReport, error) {

	var report []Model.ExpenseReport
	layout := "2006-01-02T00:00:00Z"

	yearNow, monthNow, dayNow := time.Now().Date()

	expense, err := s.repo.GetExpenseByCategory(ctx, category, userID)
	if err != nil {
		return nil, err
	}

	//total per Month
	TotalMonth := 0

	for _, value := range expense {

		date, err := time.Parse(layout, value.Date)
		if err != nil {
			return nil, err
		}

		year, month, _ := date.Date()

		if year == yearNow && month == monthNow {

			TotalMonth = TotalMonth + int(value.Amount)
		}

	}
	report = append(report, Model.ExpenseReport{
		TotalAmount: float64(TotalMonth),
		Category:    category,
		Date:        time.Now().Format(layout),
	})

	// per Day
	TotalDay := 0
	for _, value := range expense {

		date, err := time.Parse(layout, value.Date)
		if err != nil {
			return nil, err
		}

		year, month, day := date.Date()

		if year == yearNow && month == monthNow && day == dayNow {
			TotalDay += int(value.Amount)
		}

	}

	report = append(report, Model.ExpenseReport{
		TotalAmount: float64(TotalDay),
		Category:    category,
		Date:        time.Now().Format(layout),
	})

	// per year
	TotalYear := 0
	for _, value := range expense {

		date, err := time.Parse(layout, value.Date)
		if err != nil {
			return nil, err
		}

		year, _, _ := date.Date()

		if year == yearNow {
			TotalYear += int(value.Amount)
		}

	}
	report = append(report, Model.ExpenseReport{
		TotalAmount: float64(TotalYear),
		Category:    category,
		Date:        time.Now().Format(layout),
	})

	return report, nil
}
