package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)



func main() {
	cities := []string{
	"Columbus, OH",
	"Seattle, WA",
	"Austin, TX",
	"Miami, FL",
	"Denver, CO",
}

	showWelcome()
	result, err := showMenu("Select a city\n", cities, os.Stdin)
	if err != nil {
		fmt.Printf("unexpected error with menu display: %v\n", err)
		os.Exit(1)
	}
	selectedCity := cities[result - 1]

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	newAPIKey, err := loadAPIKey(".env")
	if err != nil {
		fmt.Printf("failed to load APIKey: %v\n", err)
		os.Exit(1)
	}

	weatherData, err := fetchWeather(newAPIKey, selectedCity, client)
	if err != nil {
		fmt.Printf("failed to get weather data: %v\n", err)
		return
	}

	state := AppState{
		City: selectedCity,
		Weather: weatherData,
		LastUpdated: time.Now(),
	}

	weatherOptions := getWeatherOptions()
	

	weatherInformationSelection, err := showMenu("Select Weather Information\n", weatherOptions, os.Stdin)
	if err != nil {
		fmt.Printf("unexpected error with menu display: %v\n", err)
		os.Exit(1)
	}

	displayWeather(weatherInformationSelection, &state)

	runApp(&state, newAPIKey, client, cities)
}
