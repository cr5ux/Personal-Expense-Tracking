package Model

import "time"

type Session struct {
	SessionID    string    `json:"SessionID" db:"Session_SessionID_PK"`
	UserID       string    `json:"UserID" db:"Users_userID"`
	RefreshToken string    `json:"RefreshToken" db:"RefreshTokenHash"`
	CreatedAt    time.Time `json:"CreatedAt" db:"CreatedAt"`
	ExpiresAt    time.Time `json:"ExpiresAt" db:"ExpiredAt"`
	Revoked      bool      `json:"Revoked" db:"Revoked"`
}
