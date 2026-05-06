package config

import (
	"github.com/joho/godotenv"
	loggerGolang "github.com/micronetbd/logger-golang"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"github.com/micronetbd/salesforce-golang"
	"log"
	"os"
)

func GetConfigFromEnv() *Config {
	cfg := getConfig()
	if !cfg.loaded {
		err := godotenv.Load(envFilePath)
		if err != nil {
			log.Printf(".env file was not loaded")
		}

		cfg.Database = DatabaseConfig{
			Host:       os.Getenv("DB_HOST"),
			Port:       os.Getenv("DB_PORT"),
			User:       os.Getenv("DB_USER"),
			Pass:       os.Getenv("DB_PASS"),
			Name:       os.Getenv("DB_NAME"),
			Migrations: os.Getenv("DB_MIGRATIONS"),
		}

		// Specify default path if not provided
		if cfg.Database.Migrations == "" {
			cfg.Database.Migrations = migrationsPath
		}

		cfg.Flags = GetFlagsFromEnv()

		cfg.Logger = loggerGolang.NewLoggerExporterConfig()

		cfg.RabbitMQ = message.GetConfigFromEnv()

		cfg.Salesforce = salesforce.Config{
			Url:      os.Getenv("SF_PROXY_URL"),
			Username: os.Getenv("SF_PROXY_BASIC_AUTH_USER"),
			Password: os.Getenv("SF_PROXY_BASIC_AUTH_PASS"),
		}

		cfg.loaded = true
	}
	return cfg
}
