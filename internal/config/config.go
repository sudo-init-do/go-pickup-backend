package config

import (
	"log"
	"os"
)

type Config struct {
	DatabaseURL string
	RedisAddr   string
	JWTSecret   string
	AppPort     string
}

func Load() *Config {
	cfg := &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisAddr:   os.Getenv("REDIS_ADDR"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		AppPort:     os.Getenv("APP_PORT"),
	}

	// Fail if essential configuration is missing
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL not set")
	}
	if cfg.RedisAddr == "" {
		log.Fatal("REDIS_ADDR not set")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET not set")
	}
	if cfg.AppPort == "" {
		cfg.AppPort = "9090"
	}

	log.Println("Environment variables loaded successfully")
	return cfg
}
