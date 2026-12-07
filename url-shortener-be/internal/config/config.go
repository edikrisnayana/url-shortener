package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL      string
	HTTPAddr         string
	DatabaseMaxConns int32
}

func Load() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	maxConns := int64(10)
	if value := os.Getenv("DB_MAX_CONNS"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil || parsed < 1 {
			return Config{}, fmt.Errorf("DB_MAX_CONNS must be a positive integer")
		}
		maxConns = parsed
	}

	return Config{
		DatabaseURL:      databaseURL,
		HTTPAddr:         httpAddr,
		DatabaseMaxConns: int32(maxConns),
	}, nil
}
