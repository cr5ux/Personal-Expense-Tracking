package Repo

import (
	"PersonalExpenseTracking/Internal/Model"
	"context"

	"github.com/jmoiron/sqlx"
)

type SessionRepo struct {
	db *sqlx.DB
}

type Session interface {
	CreateSession(ctx context.Context, session Model.Session) (string, error)
	UpdateRefreshToken(ctx context.Context, session Model.Session) (string, error)

	GetAllSessions(ctx context.Context, userID string) ([]Model.Session, error)
	GetActiveSession(ctx context.Context, refreshToken string) (Model.Session, error)
	GetRefreshToken(ctx context.Context, sessionID string) (string, error)

	RevokeSession(ctx context.Context, sessionID string) (string, error)
}

func NewSessionRepo() *SessionRepo {
	return &SessionRepo{}
}

func (s *SessionRepo) CreateSession(ctx context.Context, session Model.Session) (string, error) {

	_, err := s.db.ExecContext(ctx, "INSERT INTO Sessions (SessionID, UserID, RefreshToken, CreatedAt, ExpiresAt) VALUES (?, ?, ?, ?, ?)", session.SessionID, session.UserID, session.RefreshToken, session.CreatedAt, session.ExpiresAt)

	if err != nil {
		return "", err
	}

	return "Session Created", nil
}

func (s *SessionRepo) UpdateRefreshToken(ctx context.Context, session Model.Session) (string, error) {

	_, err := s.db.ExecContext(ctx, "UPDATE Sessions SET RefreshToken = ? WHERE SessionID = ?", session.RefreshToken, session.SessionID)

	if err != nil {
		return "", err
	}

	return "Token Updated", nil

}

func (s *SessionRepo) GetAllSessions(ctx context.Context, userID string) ([]Model.Session, error) {

	var sessions []Model.Session

	err := s.db.SelectContext(ctx, &sessions, "SELECT * FROM Sessions WHERE UserID = ?", userID)

	if err != nil {
		return nil, err
	}

	return sessions, nil

}

func (s *SessionRepo) GetActiveSession(ctx context.Context, refreshToken string) (Model.Session, error) {

	var session Model.Session

	err := s.db.GetContext(ctx, &session, "SELECT * FROM Sessions WHERE RefreshToken = ?", refreshToken)

	if err != nil {
		return Model.Session{}, err
	}

	return session, nil

}

func (s *SessionRepo) GetRefreshToken(ctx context.Context, sessionID string) (string, error) {

	var refreshToken string

	err := s.db.GetContext(ctx, &refreshToken, "SELECT RefreshToken FROM Sessions WHERE SessionID = ?", sessionID)

	if err != nil {
		return "", err
	}

	return refreshToken, nil

}

func (s *SessionRepo) RevokeSession(ctx context.Context, sessionID string) (string, error) {

	_, err := s.db.ExecContext(ctx, "UPDATE Sessions SET Revoked = ? WHERE SessionID = ?", true, sessionID)

	if err != nil {
		return "", err
	}

	return "Session Revoked", nil

}
