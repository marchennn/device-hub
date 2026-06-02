package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"sync"

	"github.com/joho/godotenv"
)

type Config struct {
	SERVER_PORT  uint16
	SERVER_HOST  string
	DATABASE_URL string
	RABBITMQ_URL string
	REDIST_PORT  uint16
	REDIST_HOST  string
	LEVEL_LOGGER slog.Level
}

var (
	onceConfig sync.Once
	config     *Config
)

func levelLoggerConv(level string) slog.Level {
	switch level {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelDebug
	}
}

func GetConfig() *Config {
	var err error
	onceConfig.Do(func() {
		err = godotenv.Overload()
		if err != nil {
			panic(fmt.Sprintf(".env error : %s", err))
		}
		port, err := strconv.Atoi(os.Getenv("SERVER_PORT"))
		if err != nil {
			panic(fmt.Sprintf(".env error : %s", err))
		}
		redistport, err := strconv.Atoi(os.Getenv("REDIS_PORT"))
		if err != nil {
			panic(fmt.Sprintf(".env error : %s", err))
		}

		host := os.Getenv("SERVER_HOST")
		resdisthost := os.Getenv("REDIS_HOST")
		databaseCredsHost := os.Getenv("DATABASE_URL")
		brokerRabitMQHost := os.Getenv("RABBITMQ_URL")
		levelLogger := levelLoggerConv(os.Getenv("LEVEL_LOGGER"))
		config = &Config{
			SERVER_PORT:  uint16(port),
			SERVER_HOST:  host,
			REDIST_PORT:  uint16(redistport),
			REDIST_HOST:  resdisthost,
			DATABASE_URL: databaseCredsHost,
			RABBITMQ_URL: brokerRabitMQHost,
			LEVEL_LOGGER: levelLogger,
		}
	})
	return config
}
