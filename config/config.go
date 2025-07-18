package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

const (
	EnvLocal      = "local"
	EnvDev        = "dev"
	EnvProduction = "prod"
)

type Config struct {
	Env         string
	StoragePath string
	HTTPServer  HTTPServer
	Logger      Logger
	Postgres    Postgres
	MongoDB     MongoDB
}

type HTTPServer struct {
	Address     string
	Timeout     time.Duration
	IdleTimeout time.Duration
}

type Logger struct {
	Level string
}

type Postgres struct {
	ConnString string
}

type MongoDB struct {
	URI string
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it:", err)
	}

	cfg := &Config{
		Env:         getEnv("ENV", "local"),
		StoragePath: getEnv("STORAGE_PATH", "./storage"),
		HTTPServer: HTTPServer{
			Address:     getEnv("SERVER_ADDRESS", ":3000"),
			Timeout:     getDurationEnv("SERVER_TIMEOUT", "4s"),
			IdleTimeout: getDurationEnv("SERVER_IDLE_TIMEOUT", "60s"),
		},
		Logger: Logger{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		Postgres: Postgres{
			ConnString: getEnv("PG_CONN_STRING", ""),
		},
		MongoDB: MongoDB{
			URI: getEnv("MONGODB_URI", ""),
		},
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDurationEnv(key, defaultValue string) time.Duration {
	value := getEnv(key, defaultValue)
	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Fatalf("invalid duration value for %s: %s", key, err)
	}
	return duration
}
