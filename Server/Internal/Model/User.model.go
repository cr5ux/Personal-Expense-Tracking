package Model

type User struct {
	UserID   string `json:"UserID" db:"Users_PK_UserID"`
	FullName string `json:"Full_Name" db:"Full_Name"`
	Email    string `json:"Email" db:"Email"`
	Username string `json:"Username" db:"Username"`
	Password string `json:"Password" db:"Password"`
}

type LoginResponse struct {
	UserID       string   `json:"UserID" binding:"required"`
	Email        string   `json:"Email" binding:"required"`
	Role         []string `json:"Role" binding:"required"`
	AccessToken  string   `json:"AccessToken" binding:"required"`
	RefreshToken string   `json:"RefreshToken" binding:"required"`
}

type UserCreateDTO struct {
	FullName string `json:"Full_Name" binding:"required"`
	Email    string `json:"Email" binding:"required"`
	Username string `json:"Username" binding:"required"`
	Password string `json:"Password" binding:"required"`
}
