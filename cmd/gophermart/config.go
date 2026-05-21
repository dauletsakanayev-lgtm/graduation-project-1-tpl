package main

import (
	"flag"
	"os"
)

// gophermartConfig — настройки сервиса
type gophermartConfig struct {
	RunAddress        string
	DatabaseIRI       string
	AccrualSystemAddr string
	JWTSecret         string
}

// parseConfig разбирает флаги и переменные окружения
func parseConfig() gophermartConfig {
	runAddess := flag.String("a", ":8000", "адрес и порт сервера")
	dataBAseURI := flag.String("d", "", "PostgreSQL DSN")
	accrualAddr := flag.String("r", "", "адрес системы расчета начислений")
	jwtSecret := flag.String("s", "secret-key", "ключ для JWT")
	flag.Parse()

	if v, ok := os.LookupEnv("RUN_ADDRESS"); ok {
		*runAddess = v
	}

	if v, ok := os.LookupEnv("DATABASE_URI"); ok {
		*dataBAseURI = v
	}

	if v, ok := os.LookupEnv("ACCRUAL_SYSTEM_ADDRESS"); ok {
		*accrualAddr = v
	}

	if v, ok := os.LookupEnv("SECRET_KEY"); ok {
		*jwtSecret = v
	}

	return gophermartConfig{
		RunAddress:        *runAddess,
		DatabaseIRI:       *dataBAseURI,
		AccrualSystemAddr: *accrualAddr,
		JWTSecret:         *jwtSecret,
	}
}
