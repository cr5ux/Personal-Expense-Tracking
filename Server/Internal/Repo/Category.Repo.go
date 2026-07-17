package Repo

import (
	model "PersonalExpenseTracking/Internal/Model"
	"log"

	"github.com/jmoiron/sqlx"

	"context"
)

type categoryRepository struct {
	db *sqlx.DB
}

type CategoryRepository interface {
	GetByID(ctx context.Context, id string) (*model.Category, error)
	GetByName(ctx context.Context, name string) (*model.Category, error)
	GetAll(ctx context.Context) ([]*model.Category, error)
}

// Constructor
func NewCategoryRepository(db *sqlx.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (repo *categoryRepository) GetByID(ctx context.Context, id string) (*model.Category, error) {
	Categoryid := id
	var CategoryModel model.Category

	query := `SELECT * FROM "Category" WHERE "Category_PK_CategoryID" = $1`

	err := repo.db.GetContext(ctx, &CategoryModel, query, Categoryid)
	if err != nil {
		return nil, err
	}

	return &CategoryModel, nil

}

func (repo *categoryRepository) GetByName(ctx context.Context, name string) (*model.Category, error) {

	CategoryName := name
	var CategoryModel model.Category

	query := `SELECT * FROM "Category" WHERE "Category_Name" = $1`

	err := repo.db.GetContext(ctx, &CategoryModel, query, CategoryName)
	if err != nil {
		log.Default().Println(err)
		return nil, err
	}

	return &CategoryModel, nil

}

func (repo *categoryRepository) GetAll(ctx context.Context) ([]*model.Category, error) {

	var CategoriesModel []*model.Category

	query := `SELECT * FROM "Category"`

	err := repo.db.SelectContext(ctx, &CategoriesModel, query)
	if err != nil {
		return nil, err
	}

	log.Default().Println("CategoriesModel", CategoriesModel)

	return CategoriesModel, nil

}
