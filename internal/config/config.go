package config

import (
	"fmt"
	"os"
)

type Config struct {
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresPort     string
	PostgresHost     string
	AppPort          string
}

func Load() (*Config, error) {
	postgresUser, err := getEnv("POSTGRES_USER")
	if err != nil {
		return nil, err
	}
	postgresPassword, err := getEnv("POSTGRES_PASSWORD")
	if err != nil {
		return nil, err
	}
	postgresDB, err := getEnv("POSTGRES_DB")
	if err != nil {
		return nil, err
	}
	postgresPort, err := getEnv("POSTGRES_PORT")
	if err != nil {
		return nil, err
	}
	postgresHost, err := getEnv("POSTGRES_HOST")
	if err != nil {
		return nil, err
	}
	appPort, err := getEnv("APP_PORT")
	if err != nil {
		return nil, err
	}
	return &Config{PostgresUser: postgresUser, PostgresPassword: postgresPassword, PostgresDB: postgresDB, PostgresPort: postgresPort, PostgresHost: postgresHost, AppPort: appPort}, nil
}
func (c *Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", c.PostgresUser, c.PostgresPassword, c.PostgresHost, c.PostgresPort, c.PostgresDB)
}
func getEnv(key string) (string, error) {
	result := os.Getenv(key)
	if result == "" {
		return "", fmt.Errorf("%s is not set", key)
	}
	return result, nil
}
