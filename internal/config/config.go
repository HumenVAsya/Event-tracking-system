// config/config.go
package config

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	EnvLocal      = "local"
	EnvDev        = "dev"
	EnvProduction = "prod"
)

type Config struct {
	Env         string     `env:"ENV" env-default:"local"`
	StoragePath string     `env:"STORAGE_PATH" env-default:"./storage"`
	HTTPServer  HTTPServer
	Logger      Logger
}

type HTTPServer struct {
	Address     string        `env:"SERVER_ADDRESS" env-default:":3000"`
	Timeout     time.Duration `env:"SERVER_TIMEOUT" env-default:"4s"`
	IdleTimeout time.Duration `env:"SERVER_IDLE_TIMEOUT" env-default:"60s"`
}

type Logger struct {
	Level string `env:"LOG_LEVEL" env-default:"info"`
}

func MustLoad() *Config {
	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("cannot read config from env: %s", err)
	}

	return &cfg
}