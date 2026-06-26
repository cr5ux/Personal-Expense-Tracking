package Repo

import (
	model "PersonalExpenseTracking/Model"

	"github.com/jmoiron/sqlx"
)

type categoryRepository struct {
	db *sqlx.DB
}

type CategoryRepository interface {
	GetByID(id string) (*model.Category, error)
	GetByName(name string) (*model.Category, error)
	GetAll() ([]*model.Category, error)
}

// Constructor
func NewCategoryRepository(db *sqlx.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (repo *categoryRepository) GetByID(id string) (*model.Category, error) {
	Categoryid := id
	var CategoryModel model.Category

	query := `SELECT * FROM "Category" WHERE "Category_PK_CategoryID" = $1`

	err := repo.db.Get(&CategoryModel, query, Categoryid)
	if err != nil {
		return nil, err
	}

	return &CategoryModel, nil

}

func (repo *categoryRepository) GetByName(name string) (*model.Category, error) {

	CategoryName := name
	var CategoryModel model.Category

	query := `SELECT * FROM "Category" WHERE "Category_Name" = $1`

	err := repo.db.Get(&CategoryModel, query, CategoryName)
	if err != nil {
		return nil, err
	}

	return &CategoryModel, nil

}

func (repo *categoryRepository) GetAll() ([]*model.Category, error) {

	var CategoriesModel []*model.Category

	query := `SELECT * FROM "Category"`

	err := repo.db.Select(&CategoriesModel, query)
	if err != nil {
		return nil, err
	}

	return CategoriesModel, nil

}
