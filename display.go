package main

import (
	"fmt"
)

func displayWeather(selection int, city string, weather WeatherData) {
	day := weather.Forecast.ForecastDay[0].Day
	current := weather.Current
	switch selection {
	case 1:
		fmt.Printf("Current temperature in %s: %.1f°F\n", city, *current.TempF)
	case 2:
		fmt.Printf("Today's high temperature in %s is %.1f°F\n", city, *day.MaxTempF)
	case 3:
		fmt.Printf("Today's low temperature in %s is %.1f°F\n", city, *day.MinTempF)
	case 4:
		fmt.Printf("Today's chance of rain in %s is %d%%\n", city, *day.RainChanceDay)
	case 5:
		fmt.Printf("Today's current conditions in %s are %s\n", city, current.Condition.Text)
	case 6:
    fmt.Printf(`
Complete Weather Report: %s

Current Temperature: %.1f°F
Today's High:        %.1f°F
Today's Low:         %.1f°F
Chance of Rain:      %d%%
Current Conditions:  %s

`,
        city,
        *current.TempF,
        *day.MaxTempF,
        *day.MinTempF,
        *day.RainChanceDay,
        current.Condition.Text,
    )
	}
}