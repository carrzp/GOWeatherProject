package main

import (
	"encoding/json"
	"fmt"
)

type DayWeather struct {
	MaxTempF      float64 `json:"maxtemp_f"`
	MinTempF      float64 `json:"mintemp_f"`
	RainChanceDay int     `json:"daily_chance_of_rain"`
}

type ForecastDay struct {
	Day DayWeather `json:"day"`
}

type Forecast struct {
	ForecastDay []ForecastDay `json:"forecastday"`
}

type CurrentWeather struct {
	TempF     float64 `json:"temp_f"`
	Condition struct {
		Text string `json:"text"`
	} `json:"condition"`
}

type WeatherData struct {
	Current  CurrentWeather `json:"current"`
	Forecast Forecast       `json:"forecast"`
}

func decodeWeather(jsonData []byte) (WeatherData, error) {
	var weather WeatherData
	err := json.Unmarshal(jsonData, &weather)
	if err != nil {
		return WeatherData{}, fmt.Errorf("failed to unmarshal json: %w", err)
	}
	if len(weather.Forecast.ForecastDay) == 0 {
		return WeatherData{}, fmt.Errorf("weather response contains no forecast days")
	}
	return weather, nil
}
