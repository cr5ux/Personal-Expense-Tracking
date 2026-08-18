package Services

import (
	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"context"

	"time"
)

type expenseServices struct {
	expenseRepo  Repo.ExpenseRepository
	categoryRepo Repo.CategoryRepository
}

type ExpenseService interface {
	GetReport(ctx context.Context, userID string) (Model.ExpenseReport, error)
}

func NewExpenseService(expenseRepo Repo.ExpenseRepository, categoryRepo Repo.CategoryRepository) ExpenseService {
	return &expenseServices{expenseRepo: expenseRepo, categoryRepo: categoryRepo}
}

// Per month, per Day, Per Year
func (s *expenseServices) GetReport(ctx context.Context, userID string) (Model.ExpenseReport, error) {

	var report Model.ExpenseReport
	var category []*Model.Category

	layout := "2006-01-02T00:00:00Z"

	now := time.Now()
	yearNow, monthNow, dayNow := now.Date()

	category, err := s.categoryRepo.GetAll(ctx)
	if err != nil {
		return Model.ExpenseReport{}, err
	}

	//total per Month
	TotalMonth := make(map[string]float64, len(category))

	for _, val := range category {

		expense, err := s.expenseRepo.GetExpenseByCategory(ctx, Model.ExpenseByCateoryRequestDTO{Category: val.CategoryID, Date: now.Format(layout)}, userID)
		if err != nil {
			return Model.ExpenseReport{}, err
		}

		TotalMonth[val.CategoryID] = 0

		for _, value := range expense {

			if val.CategoryID == value.Category {

				date, err := time.Parse(layout, value.Date)
				if err != nil {
					return Model.ExpenseReport{}, err
				}

				year, month, _ := date.Date()

				if year == yearNow && month == monthNow {

					TotalMonth[val.CategoryID] += value.Amount
				}
			}

		}

	}

	// per Day
	TotalDay := make(map[string]float64, len(category))

	for _, val := range category {

		expense, err := s.expenseRepo.GetExpenseByCategory(ctx, Model.ExpenseByCateoryRequestDTO{Category: val.CategoryID, Date: now.Format(layout)}, userID)
		if err != nil {
			return Model.ExpenseReport{}, err
		}

		TotalDay[val.CategoryID] = 0

		for _, value := range expense {

			if val.CategoryID == value.Category {

				date, err := time.Parse(layout, value.Date)
				if err != nil {
					return Model.ExpenseReport{}, err
				}

				year, month, day := date.Date()
				if year == yearNow && month == monthNow && day == dayNow {

					TotalDay[val.CategoryID] += value.Amount
				}
			}

		}

	}

	// per year

	Totalyear := make(map[string]float64, len(category))

	for _, val := range category {

		expense, err := s.expenseRepo.GetExpenseByCategory(ctx, Model.ExpenseByCateoryRequestDTO{Category: val.CategoryID, Date: now.Format(layout)}, userID)
		if err != nil {
			return Model.ExpenseReport{}, err
		}

		Totalyear[val.CategoryID] = 0
		for _, value := range expense {

			if val.CategoryID == value.Category {

				date, err := time.Parse(layout, value.Date)
				if err != nil {
					return Model.ExpenseReport{}, err
				}

				year, _, _ := date.Date()

				if year == yearNow {

					Totalyear[val.CategoryID] += value.Amount
				}
			}

		}

	}

	report = Model.ExpenseReport{
		TotalMonth: TotalMonth,
		TotalDay:   TotalDay,
		TotalYear:  Totalyear,
		Date:       time.Now().Format(layout),
	}

	return report, nil
}
