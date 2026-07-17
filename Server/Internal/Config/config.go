package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	RedirectURL  string

	CryptKey string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		TenantID:     os.Getenv("ENTRA_TENANT_ID"),
		ClientID:     os.Getenv("ENTRA_CLIENT_ID"),
		ClientSecret: os.Getenv("ENTRA_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("ENTRA_REDIRECT_URL"),

		CryptKey: os.Getenv("CRYPT_KEY"),
	}
}
