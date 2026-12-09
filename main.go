package main

import (
	"fmt"
)

func main() {
	url := buildURL()

	weather, err := getWeather(url)
	if err != nil {
		fmt.Printf("failed to get weather data %v", err)
		return
	}

	fmt.Println(string(weather))
}
