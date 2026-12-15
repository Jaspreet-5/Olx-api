package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseUrl string
}

func MustLoad() Config {
	if err := godotenv.Load(); err != nil {
		panic("Something wrong with Environment variables, Didn't load!")
	}

	port := os.Getenv("PORT")
	if port == "" {
		panic("Port is required!")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		panic("Database URL is requierd!")
	}

	return Config{
		Port:        ":3000",
		DatabaseUrl: dbUrl,
	}
}
