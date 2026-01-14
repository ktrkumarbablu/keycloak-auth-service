package config

import (
	"os"
)

type Config struct {
	Port                  string
	KeycloakURL           string
	KeycloakRealm         string
	KeycloakClientID      string
	KeycloakClientSecret  string
	KeycloakAdmin         string
	KeycloakAdminPassword string
	PostgresDSN           string
	JWTSecret             string
}

func LoadConfig() *Config {
	return &Config{
		Port:                  getEnv("PORT", "8086"),
		KeycloakURL:           getEnv("KEYCLOAK_URL", "http://localhost:8085"),
		KeycloakRealm:         getEnv("KEYCLOAK_REALM", "myrealm"),
		KeycloakClientID:      getEnv("KEYCLOAK_CLIENT_ID", "go-client"),
		KeycloakClientSecret:  getEnv("KEYCLOAK_CLIENT_SECRET", ""), // Optional for public clients
		KeycloakAdmin:         getEnv("KEYCLOAK_ADMIN", "admin"),
		KeycloakAdminPassword: getEnv("KEYCLOAK_ADMIN_PASSWORD", "admin"),
		PostgresDSN:           getEnv("POSTGRES_DSN", "host=localhost user=keycloak password=password dbname=keycloak port=5433 sslmode=disable TimeZone=Asia/Shanghai"),
		JWTSecret:             getEnv("JWT_SECRET", "my_super_secret_key_123"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
