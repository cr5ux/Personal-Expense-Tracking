package Services

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	config "PersonalExpenseTracking/Internal/Config"
	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"PersonalExpenseTracking/utils"
	"errors"
	"log"
	"slices"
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

	log.Default().Println("MicrosoftClaim", MicrosoftClaim)

	//verify MFA

	if !slices.Contains(MicrosoftClaim.AMR, "mfa") {
		return Model.LoginResponse{}, errors.New("MFA is required")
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
	hash, err := utils.Hash(refreshToken)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	session := Model.Session{
		SessionID:    uuid.NewString()[:5],
		UserID:       user.UserID,
		RefreshToken: hash,
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
		CreatedAt:    time.Now(),
		Revoked:      false,
	}
	message, err := s.session.CreateSession(c, session)
	if err != nil {
		return Model.LoginResponse{}, err
	}
	log.Default().Println(message)

	// prepare Response
	loginReponse := Model.LoginResponse{
		UserID:       user.UserID,
		Email:        user.Email,
		Role:         auth.MapRole(MicrosoftClaim.Groups),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	log.Default().Println("login repsonse Autehnticate", loginReponse)

	return loginReponse, nil

}

func (s *AuthService) RefreshToken(context *gin.Context) (Model.LoginResponse, error) {

	token := context.Query("refreshToken")

	tokenHash, err := utils.Hash(token)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// Retrieve the Claim
	claims, err := auth.ValidateRefreshToken(token)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	// Check Session
	session, err := s.session.GetActiveSession(context, tokenHash)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	if session.Revoked {
		return Model.LoginResponse{}, errors.New("session is revoked")
	}

	if session.ExpiresAt.Before(time.Now()) {
		s.session.RevokeSession(context, session.SessionID)
		return Model.LoginResponse{}, errors.New("session is expired")
	}

	//compare the Refresh Tokens
	SessionHash, err := utils.Hash(session.RefreshToken)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	if !utils.CheckHash(SessionHash, tokenHash) {
		return Model.LoginResponse{}, errors.New("Invalid Token")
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

	hash, err := utils.Hash(refreshToken)
	if err != nil {
		return Model.LoginResponse{}, err
	}

	_, err = s.session.UpdateRefreshToken(context, Model.Session{
		SessionID:    session.SessionID,
		RefreshToken: hash,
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

func (s *AuthService) Logout(context *gin.Context) error {

	token := context.Query("refreshToken")

	tokenHash, err := utils.Hash(token)
	if err != nil {
		return err
	}

	session, err := s.session.GetActiveSession(context, tokenHash)
	if err != nil {
		return err
	}

	log.Default().Println("session", session)
	message, err := s.session.RevokeSession(context, session.SessionID)
	if err != nil {
		return err
	}
	log.Default().Println(message)
	return nil

}
