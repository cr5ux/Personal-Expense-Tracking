package Model

import "time"

type Session struct {
	SessionID    string    `json:"SessionID" db:"SessionID"`
	UserID       string    `json:"UserID" db:"Users_PK_UserID"`
	RefreshToken string    `json:"RefreshToken" db:"RefreshToken"`
	CreatedAt    time.Time `json:"CreatedAt" db:"CreatedAt"`
	ExpiresAt    time.Time `json:"ExpiresAt" db:"ExpiresAt"`
	Revoked      bool      `json:"Revoked" db:"Revoked"`
}
