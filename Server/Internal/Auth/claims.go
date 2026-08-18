package auth

import "github.com/golang-jwt/jwt/v5"

type OIDCClaims struct {
	Sub    string   `json:"sub"`
	Email  string   `json:"email"`
	Name   string   `json:"name"`
	Groups []string `json:"groups"`
	// AMR contains authentication methods used (e.g., "pwd", "mfa", "hwk").
	AMR []string `json:"amr"`
}

type JWTClaims struct {
	UserID string   `json:"UserID"`
	Email  string   `json:"Email"`
	Role   []string `json:"Role"`
	jwt.RegisteredClaims
}
 