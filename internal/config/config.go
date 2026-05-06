package config

import (
	"fmt"
	loggerGolang "github.com/micronetbd/logger-golang"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"github.com/micronetbd/salesforce-golang"
)

var cfg *Config

type Config struct {
	loaded     bool
	Database   DatabaseConfig `yaml:"database"`
	Flags      *Flags
	Logger     *loggerGolang.LoggerExporterConfig
	RabbitMQ   *message.RabbitMQConfig
	Salesforce salesforce.Config `yaml:"salesforce"`
}

type DatabaseConfig struct {
	Host       string `yaml:"host"`
	Port       string `yaml:"port"`
	User       string `yaml:"user"`
	Pass       string `yaml:"pass"`
	Name       string `yaml:"name"`
	Migrations string `yaml:"migrations"`
}

func (dbconf *DatabaseConfig) GetConnString() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", dbconf.Host, dbconf.Port, dbconf.User, dbconf.Pass, dbconf.Name)
}

func getConfig() *Config {
	if cfg == nil {
		cfg = &Config{
			loaded: false,
		}
	}

	return cfg
}
