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

func runApp(state *AppState, apikey string, client *http.Client) {

	weatherOptions := []string{
		"Current Temperature",
		"Today's High",
		"Today's Low",
		"Chance of Rain",
		"Current Conditions",
		"Complete Weather Report",
	}

	for {
		navigationOptions := []string{
			"View another weather measurement",
			"Select another city",
			"Refresh current weather",
			"Exit GOWeather",
		}

		result, err := showMenu("What would you like to do next?", navigationOptions, os.Stdin)
		if err != nil {
		fmt.Printf("unexpected error with menu display: %v", err)
			return
		}
		
		switch result {
		case 1:
			selection, err := showMenu("Select weather information", weatherOptions, os.Stdin)
			if err != nil {
				fmt.Printf("unexpected error with menu selection: %v\n", err)
				return
			}
			displayWeather(selection, state.City, state.Weather)

		case 2:
			

		}
		if result == 4 {
			fmt.Println("Thanks for using GOWeather, goodbye!")
			return
		}	
	}
}