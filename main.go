package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {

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

	fmt.Println(string(weather))
}
