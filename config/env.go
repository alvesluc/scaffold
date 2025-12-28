package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	PublicHost             string
	Port                   string
	PostgresHost           string
	PostgresPort           string
	PostgresUser           string
	PostgresName           string
	PostgresPassword       string
	DBUrl                  string
	GoogleClientID         string
	GoogleClientSecret     string
	GoogleRedirectURL      string
	GoogleScopes           string
	JWTSecret              string
	JWTExpirationInSeconds int64
}

var Envs = initConfig()

func initConfig() Config {
	envPath := os.Getenv("ENV_PATH")

	if envPath == "" {
		envPath = ".env"
	}

	if err := godotenv.Load(envPath); err != nil {
		log.Fatalf("could not load environment file %s: %s", envPath, err)
	}

	return Config{
		PublicHost: getEnv("PUBLIC_HOST", "http://localhost"),
		Port:       getEnv("PORT", "8080"),

		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:     getEnv("POSTGRES_USER", "local_user"),
		PostgresName:     getEnv("POSTGRES_DB", "local_db"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "local_password"),
		DBUrl:            getEnv("DB_URL", "postgres://local_user:local_password@localhost:5432/local_db?sslmode=disable"),

		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", "where-is-the-secret?"),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:3000/google-sign-in/callback"),
		GoogleScopes:       getEnv("GOOGLE_SCOPES", "openid,https://www.googleapis.com/auth/userinfo.email,https://www.googleapis.com/auth/userinfo.profile"),

		JWTSecret:              getEnv("JWT_SECRET", "where-is-the-secret?"),
		JWTExpirationInSeconds: getEnvAsInt("JWT_EXPIRATION_IN_SECONDS", 60*60*24*7),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return fallback
}

func getEnvAsInt(key string, fallback int64) int64 {
	if value, ok := os.LookupEnv(key); ok {
		i, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fallback
		}

		return i
	}

	return fallback
}
