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
	result, err := showMenu("Select a city", cities, os.Stdin)
	if err != nil {
		fmt.Printf("unexpected error with menu display: %v", err)
		os.Exit(1)
	}
	selectedCity := cities[result - 1]

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	newAPIKey, err := loadAPIKey(".env")
	if err != nil {
		fmt.Printf("failed to load APIKey: %v", err)
		os.Exit(1)
	}

	url := buildURL(newAPIKey, selectedCity)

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

	state := AppState{
		City: selectedCity,
		Weather: weatherData,
		LastUpdated: time.Now(),
	}

	weatherOptions := []string{
		"Current Temperature",
		"Today's High",
		"Today's Low",
		"Chance of Rain",
		"Current Conditions",
		"Complete Weather Report",
	}

	weatherInformationSelection, err := showMenu("Select Weather Information", weatherOptions, os.Stdin)
	if err != nil {
		fmt.Printf("unexpected error with menu display: %v", err)
		os.Exit(1)
	}

	displayWeather(weatherInformationSelection, selectedCity, weatherData)

	runApp(&state, newAPIKey, client)
}
