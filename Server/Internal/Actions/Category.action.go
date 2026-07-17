package Actions

import (
	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"

	"context"
)

type CategoryAction struct {
	repo Repo.CategoryRepository
}

func NewCategoryAction(repo Repo.CategoryRepository) *CategoryAction {
	return &CategoryAction{repo}
}

func (a *CategoryAction) GetAll(ctx context.Context) ([]*Model.Category, error) {
	return a.repo.GetAll(ctx)
}

func (a *CategoryAction) GetByID(ctx context.Context, id string) (*Model.Category, error) {
	return a.repo.GetByID(ctx, id)
}

func (a *CategoryAction) GetByName(ctx context.Context, name string) (*Model.Category, error) {
	return a.repo.GetByName(ctx, name)
}
