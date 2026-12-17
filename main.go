package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {

	showWelcome()

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	newAPIKey, err := loadAPIKey(".env")
	if err != nil {
		fmt.Printf("failed to load APIKey: %v", err)
		os.Exit(1)
	}

	url := buildURL(newAPIKey, "Delaware, OH")

	weather, err := getWeather(url, client)
	if err != nil {
		fmt.Printf("failed to get weather data %v", err)
		return
	}

	weatherData, err := decodeWeather(weather)
	if err != nil {
		fmt.Printf("failed to decode weather data: %v\n", err)
		return
	}
	fmt.Printf("Current conditions are: %s\n", weatherData.Current.Condition.Text)
}
