package config

import (
	"time"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env          string `yaml:"env" env:"ENV" default:"prod" env-required:"true"`
	PostgresPath string `yaml:"postgres_path" env:"POSTGRES_PATH" env-required:"true"`
	HTTPServer   HTTPServer `yaml:"http_server"`
}

type HTTPServer struct {
	Address         string `yaml:"address" env:"ADDRESS" default:"localhost:8080" env-required:"true"`
	HTTPTimeout     time.Duration `yaml:"http_timeout" env:"HTTP_TIMEOUT" default:"5s" env-required:"true"`
	PostgresTimeout time.Duration `yaml:"postgres_timeout" env:"POSTGRES_TIMEOUT" default:"5s" env-required:"true"`
	IdleTimeout     time.Duration `yaml:"idle_timeout" env:"IDLE_TIMEOUT" default:"5s" env-required:"true"`
}

var cfg Config

const op = "ticket-booking-app/internal/config/config.go-ConfigMustLoad"

const defaultEnvConfigPath = "CONFIG_PATH"

func ConfigMustLoad() (*Config, error) {

	configPath := os.Getenv(defaultEnvConfigPath)
	if configPath == "" {
		configPath = "./config/config.yaml"
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %s", op, err)
	}

	return &cfg, nil

}