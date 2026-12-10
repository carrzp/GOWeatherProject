package main

import (
	"fmt"
	"os"
)

func loadAPIKey() (string, error) {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("apikey is missing")
	}
	return apiKey, nil
}
