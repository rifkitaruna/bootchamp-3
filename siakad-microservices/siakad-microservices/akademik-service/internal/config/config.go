package config

import "os"

type Config struct {
	Port  string
	DBDSN string
}

func LoadConfig() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://siakad_user:siakad_password@localhost:5432/siakad_db?sslmode=disable"
	}

	return Config{
		Port:  port,
		DBDSN: dsn,
	}
}