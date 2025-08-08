package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBConnection string
	DBHost       string
	DBPort       string
	DBName       string
	DBUser       string
	DBPassword   string
}

var cfg *Config

func LoadConfig() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg = &Config{
		DBConnection: os.Getenv("DB_CONNECTION"),
		DBHost:       os.Getenv("DB_HOST"),
		DBPort:       os.Getenv("DB_PORT"),
		DBName:       os.Getenv("DB_DATABASE"),
		DBUser:       os.Getenv("DB_USERNAME"),
		DBPassword:   os.Getenv("DB_PASSWORD"),
	}

	return cfg

}

func Get() *Config {
	return cfg
}
