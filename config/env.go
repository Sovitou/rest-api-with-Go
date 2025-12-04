package config

import (
	"os"

	"github.com/joho/godotenv"
)

type config struct {
	PublicHost string
	Port       string
	DBUser     string
	DBPassword string
	DBHost     string
	DBName     string
}

var ENV = initConfig()

func initConfig() *config {
	godotenv.Load()
	return &config{
		PublicHost: getEnv("PUBLIC_HOST", "localhost"),
		Port:       getEnv("PORT", "8080"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1:3306"),
		DBName:     getEnv("DB_NAME", "rest-api"),
	}
}

func getEnv(key, fallback string) string {
	// This function would normally retrieve environment variables.
	// It has the default value and fallback value 

	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}