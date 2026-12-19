package main

import (
	"fmt"
	"time"
)

func displayWeather(selection int, state *AppState) {
	day := state.Weather.Forecast.ForecastDay[0].Day
	current := state.Weather.Current
	switch selection {
	case 1:
		fmt.Printf("Current temperature in %s: %.1f°F\n\n", state.City, *current.TempF)
	case 2:
		fmt.Printf("Today's high temperature in %s is %.1f°F\n\n", state.City, *day.MaxTempF)
	case 3:
		fmt.Printf("Today's low temperature in %s is %.1f°F\n\n", state.City, *day.MinTempF)
	case 4:
		fmt.Printf("Today's chance of rain in %s is %d%%\n\n", state.City, *day.RainChanceDay)
	case 5:
		fmt.Printf("Today's current conditions in %s are %s\n\n", state.City, current.Condition.Text)
	case 6:
    fmt.Printf(`
Complete Weather Report: %s

Current Temperature: %.1f°F
Today's High:        %.1f°F
Today's Low:         %.1f°F
Chance of Rain:      %d%%
Current Conditions:  %s


`,
        state.City,
        *current.TempF,
        *day.MaxTempF,
        *day.MinTempF,
        *day.RainChanceDay,
        current.Condition.Text,
    )
	}
	time.Sleep(400 * time.Millisecond)
	fmt.Printf("Weather retrieved: %v\n\n", state.LastUpdated.Format("Jan 2, 2006 at 3:04 PM"))
}