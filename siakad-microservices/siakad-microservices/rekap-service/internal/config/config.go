package config

import (
	"os"
	"time"
)

type Config struct {
	Port                  string
	AkademikBaseURL       string
	AkademikClientTimeout time.Duration
}

func LoadConfig() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	baseURL := os.Getenv("AKADEMIK_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8081"
	}

	timeoutStr := os.Getenv("AKADEMIK_CLIENT_TIMEOUT")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		timeout = 2 * time.Second
	}

	return Config{
		Port:                  port,
		AkademikBaseURL:       baseURL,
		AkademikClientTimeout: timeout,
	}
}