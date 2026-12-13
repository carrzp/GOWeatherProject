package main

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
