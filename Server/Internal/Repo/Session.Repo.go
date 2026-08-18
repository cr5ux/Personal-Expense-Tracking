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

func NewSessionRepo(db *sqlx.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (s *SessionRepo) CreateSession(ctx context.Context, session Model.Session) (string, error) {

	_, err := s.db.ExecContext(ctx, `INSERT INTO "Session" ("Session_SessionID_PK", "Users_userID", "RefreshTokenHash", "CreatedAt", "ExpiredAt") VALUES ($1, $2, $3, $4, $5)`, session.SessionID, session.UserID, session.RefreshToken, session.CreatedAt, session.ExpiresAt)

	if err != nil {
		return "", err
	}

	return "Session Created", nil
}

func (s *SessionRepo) UpdateRefreshToken(ctx context.Context, session Model.Session) (string, error) {

	_, err := s.db.ExecContext(ctx, `UPDATE "Session" SET "RefreshTokenHash" = $1 WHERE "Session_SessionID_PK" = $2`, session.RefreshToken, session.SessionID)

	if err != nil {
		return "", err
	}

	return "Token Updated", nil

}

func (s *SessionRepo) GetAllSessions(ctx context.Context, userID string) ([]Model.Session, error) {

	var sessions []Model.Session

	err := s.db.SelectContext(ctx, &sessions, `SELECT * FROM "Session" WHERE "Users_userID" = $1`, userID)

	if err != nil {
		return nil, err
	}

	return sessions, nil

}

func (s *SessionRepo) GetActiveSession(ctx context.Context, refreshToken string) (Model.Session, error) {

	var session Model.Session

	err := s.db.GetContext(ctx, &session, `SELECT * FROM "Session" WHERE "RefreshTokenHash" = $1`, refreshToken)

	if err != nil {
		return Model.Session{}, err
	}

	return session, nil

}

func (s *SessionRepo) GetRefreshToken(ctx context.Context, sessionID string) (string, error) {

	var refreshToken string

	err := s.db.GetContext(ctx, &refreshToken, `SELECT "RefreshTokenHash" FROM "Session" WHERE "Session_SessionID_PK" = $1`, sessionID)

	if err != nil {
		return "", err
	}

	return refreshToken, nil

}

func (s *SessionRepo) RevokeSession(ctx context.Context, sessionID string) (string, error) {

	_, err := s.db.ExecContext(ctx, `UPDATE "Session" SET "Revoked" = $1 WHERE "Session_SessionID_PK" = $2`, true, sessionID)

	if err != nil {
		return "", err
	}

	return "Session Revoked", nil

}
