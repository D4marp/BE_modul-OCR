package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	AppPort        string
	MaxFileSizeMB  int
	OCRLanguages   string
	AllowedOrigins string
	SecretKey      string
}

var C Config

func Load() {
	C = Config{
		DBHost:         getEnv("DB_HOST", "mysql"),
		DBPort:         getEnv("DB_PORT", "3306"),
		DBName:         getEnv("DB_NAME", "ocr_db"),
		DBUser:         getEnv("DB_USER", "ocr_user"),
		DBPassword:     getEnv("DB_PASSWORD", ""),
		AppPort:        getEnv("APP_PORT", "8000"),
		MaxFileSizeMB:  getEnvInt("MAX_FILE_SIZE_MB", 10),
		OCRLanguages:   getEnv("OCR_LANGUAGES", "ind+eng"),
		AllowedOrigins: getEnv("ALLOWED_ORIGINS", "http://localhost:3000"),
		SecretKey:      getEnv("SECRET_KEY", "changeme"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
