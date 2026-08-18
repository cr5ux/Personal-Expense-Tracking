package auth

import (
	config "PersonalExpenseTracking/Internal/Config"
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type OIDCService struct {
	provider *oidc.Provider
	client   *oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func NewOIDCService(cfg *config.Config) (*OIDCService, error) {

	provider, err := oidc.NewProvider(context.Background(), "https://login.microsoftonline.com/"+cfg.TenantID+"/v2.0")
	if err != nil {
		return nil, fmt.Errorf("failed to find provider: %w", err)
	}

	client := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: cfg.ClientID,
	})

	return &OIDCService{
		provider: provider,
		client:   client,
		verifier: verifier,
	}, nil
}

// Redirect user to Microsoft login
func (s *OIDCService) LoginURL(state string) string {
	return s.client.AuthCodeURL(state)
}

// Exchange code for tokens
func (s *OIDCService) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return s.client.Exchange(ctx, code)
}

// Verify and extract claims from ID token
func (s *OIDCService) VerifyIDToken(ctx context.Context, idToken string) (*oidc.IDToken, error) {

	return s.verifier.Verify(ctx, idToken)
}

// Get user info from ID token
func (s *OIDCService) GetRawIDToken(ctx context.Context, idToken *oauth2.Token) (string, error) {

	rawIDToken, ok := idToken.Extra("id_token").(string)
	if !ok {
		return "", fmt.Errorf("no id_token in response")
	}

	return rawIDToken, nil
}


