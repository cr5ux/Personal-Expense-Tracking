package Model

type User struct {
	UserID   string `json:"UserID" db:"Users_PK_UserID"`
	FullName string `json:"Full_Name" db:"Full_Name"`
	Email    string `json:"Email" db:"Email"`
	Username string `json:"Username" db:"Username"`
	Password string `json:"Password" db:"Password"`
}
