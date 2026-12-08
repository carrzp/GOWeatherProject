package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func buildURL() string {

	keyBytes, err := os.ReadFile("WEATHER_API_KEY.env")
	if err != nil {
		fmt.Println(err)
		return ""
	}

	apiKey := strings.TrimSpace(string(keyBytes))

	return fmt.Sprintf("https://api.weatherapi.com/v1/current.json?key=%s&q=Delaware,OH", apiKey)
}

func getWeather(url string) string {

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("HTTP Request error: %v", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return string(body)
}
