package Services

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	config "PersonalExpenseTracking/Internal/Config"
	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"PersonalExpenseTracking/utils"
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthService struct {
	oidc *auth.OIDCService

	session *Repo.SessionRepo
	repo    Repo.UserRepository
	cfg     *config.Config
}

func NewAuthService(oidc *auth.OIDCService, repo Repo.UserRepository, session *Repo.SessionRepo, cfg *config.Config) *AuthService {

	return &AuthService{
		oidc:    oidc,
		repo:    repo,
		session: session,
		cfg:     cfg,
	}
}

func (s *AuthService) Login() string {

	state := "secret"

	return s.oidc.LoginURL(state)

}

func (s *AuthService) Authenticate(c *gin.Context) (Model.LoginResponse, error) {

	//exchange

	token, err := s.oidc.Exchange(c, c.Query("code"))
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// get ID token

	rawIDToken, err := s.oidc.GetRawIDToken(c, token)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// verify

	IDToken, err := s.oidc.VerifyIDToken(c, rawIDToken)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// get user info
	var MicrosoftClaim auth.OIDCClaims

	err = IDToken.Claims(&MicrosoftClaim)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// Finduser

	user, err := s.repo.GetUserByEmail(c, MicrosoftClaim.Email)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	//JWT

	accessToken, err := auth.CreateAccessToken(&auth.JWTClaims{
		UserID: user.UserID,
		Email:  user.Email,
		Role:   auth.MapRole(MicrosoftClaim.Groups),
	})
	if err != nil {
		return Model.LoginResponse{}, err
	}

	refreshToken, err := auth.CreateRefreshToken(&auth.JWTClaims{
		UserID: user.UserID,
		Email:  user.Email,
		Role:   auth.MapRole(MicrosoftClaim.Groups),
	})
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// store session
	cipher, err := utils.Encrypt(refreshToken, s.cfg.CryptKey)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	session := Model.Session{
		SessionID:    uuid.New().String(),
		UserID:       user.UserID,
		RefreshToken: cipher,
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
		CreatedAt:    time.Now(),
		Revoked:      false,
	}
	s.session.CreateSession(c, session)

	// prepare Response
	loginReponse := Model.LoginResponse{
		UserID:       user.UserID,
		Email:        user.Email,
		Role:         auth.MapRole(MicrosoftClaim.Groups),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return loginReponse, nil

}

func (s *AuthService) RefreshToken(context *gin.Context) (Model.LoginResponse, error) {

	token := context.Query("refreshToken")

	// Retrieve the Claim
	claims, err := auth.ValidateRefreshToken(token)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// Check Session
	session, err := s.session.GetActiveSession(context, token)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	if session.Revoked {
		return Model.LoginResponse{}, errors.New("session is revoked")
	}

	if session.ExpiresAt.Before(time.Now()) {
		return Model.LoginResponse{}, errors.New("session is expired")
	}

	// Generate new Tokens
	accessToken, err := auth.CreateAccessToken(&auth.JWTClaims{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	})
	if err != nil {
		return Model.LoginResponse{}, err

	}
	refreshToken, err := auth.CreateRefreshToken(&auth.JWTClaims{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	})
	if err != nil {
		return Model.LoginResponse{}, err
	}

	//update session

	cipher, err := utils.Encrypt(refreshToken, s.cfg.CryptKey)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	_, err = s.session.UpdateRefreshToken(context, Model.Session{
		SessionID:    session.SessionID,
		RefreshToken: cipher,
	})
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// prepare new Response
	loginReponse := Model.LoginResponse{
		UserID:       claims.UserID,
		Email:        claims.Email,
		Role:         claims.Role,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return loginReponse, nil

}

func (s *AuthService) Logout(c *gin.Context) {

}
