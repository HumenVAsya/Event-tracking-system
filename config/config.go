package config

import (
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env        string
	HTTPServer HTTPServer
	Logger     Logger
	Postgres   Postgres
	MongoDB    MongoDB
	Redis	   Redis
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

type Redis struct {
	Password string
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it:", err)
	}

	cfg := &Config{
		Env: getEnv("ENV", "local"),
		HTTPServer: HTTPServer{
			Address: getEnv("SERVER_ADDRESS", constants.ServerPort),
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
		Redis: Redis{
			Password: getEnv("REDIS_PASSWORD", ""),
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
