package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func loadAPIKey(envPath string) (string, error) {

	if envPath != "" {
		err := godotenv.Load(envPath)
		if err != nil {
			return "", fmt.Errorf("error loading env API: %w\n", err)
		}
	}
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("apikey is missing\n")
	}
	return apiKey, nil
}
