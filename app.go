package main

import (
	"fmt"
	"os"
	"time"
	"net/http"
)

type AppState struct {
	City string
	Weather WeatherData
	LastUpdated time.Time
}

func runApp(state *AppState, apiKey string, client *http.Client, cities []string) {

	weatherOptions := getWeatherOptions()

	for {
		navigationOptions := []string{
			"View another weather measurement",
			"Select another city",
			"Refresh current weather",
			"Exit GOWeather",
		}

		result, err := showMenu("What would you like to do next?\n", navigationOptions, os.Stdin)
		if err != nil {
		fmt.Printf("unexpected error with menu display: %v\n", err)
			return
		}
		
		switch result {
		case 1:
			selection, err := showMenu("Select weather information\n", weatherOptions, os.Stdin)
			if err != nil {
				fmt.Printf("unexpected error with menu selection: %v\n", err)
				return
			}
			displayWeather(selection, state)

		case 2:
			result, err := showMenu("Select another city\n", cities, os.Stdin)
			if err != nil {
				fmt.Printf("unexpected error with menu display: %v\n", err)
				return
			}
			newCity := cities[result - 1]

			newWeatherData, err := fetchWeather(apiKey, newCity, client)
			if err != nil {
				fmt.Printf("failed to get weather data from new city: %s, error: %v\n", newCity ,err)
				continue
			}

			state.City = newCity
			state.Weather = newWeatherData
			state.LastUpdated = time.Now()
			
			fmt.Printf("new city: %v\n", state.City)
			fmt.Println()

		case 3:
			newWeatherData, err := fetchWeather(apiKey, state.City, client)
			if err != nil {
				fmt.Printf("failed to refresh weather data for city: %s, error: %v\n", state.City ,err)
				continue
			}

			state.Weather = newWeatherData
			state.LastUpdated = time.Now()

			fmt.Printf("Weather data for %s refreshed successfully.\n\n", state.City)
		}
		if result == 4 {
			fmt.Println("Thanks for using GOWeather, goodbye!\n")
			return
		}	
	}
}