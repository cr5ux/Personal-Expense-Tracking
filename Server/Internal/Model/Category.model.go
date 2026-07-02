package Model

type Category struct {
	CategoryID          string `json:"CategoryID" db:"Category_PK_CategoryID"`
	CategoryName        string `json:"CategoryName" db:"Category_Name"`
	CategoryDescription string `json:"CategoryDescription" db:"Category_Description"`
}
