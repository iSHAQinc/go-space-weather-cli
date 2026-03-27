// config.go
package main

import (
	"os"

	"github.com/lpernett/godotenv"
)

type Config struct {
	UrlApod string
}

func NewConfig() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		return Config{}, err
	}

	apiKey := os.Getenv("NASA_API_KEY")

	config := Config{
		UrlApod: "https://api.nasa.gov/planetary/apod?api_key=" + apiKey,
	}

	return config, nil
}
