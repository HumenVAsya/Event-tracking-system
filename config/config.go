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
	URI          string
	DatabaseName string
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it:", err)
	}

	cfg := &Config{
		Env:         getEnv("ENV", "local"),
		StoragePath: getEnv("STORAGE_PATH", "./storage"),
		HTTPServer: HTTPServer{
			Address: getEnv("SERVER_ADDRESS", ":3000"),
		},
		Logger: Logger{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		Postgres: Postgres{
			ConnString: getEnv("PG_CONN_STRING", ""),
		},
		MongoDB: MongoDB{
			URI:          getEnv("MONGODB_URI", ""),
			DatabaseName: getEnv("MONGODB_DATABASE", "event_tracking_system"),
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
