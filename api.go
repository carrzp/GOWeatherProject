package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func buildURL(apiKey string, city string) string {
	params := url.Values{}
	params.Set("key", apiKey)
	params.Set("q", city)
	params.Set("days", "1")

	return fmt.Sprintf("https://api.weatherapi.com/v1/forecast.json?%s", params.Encode())
}

func getWeather(url string, client *http.Client) ([]byte, error) {

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("http Request error: %w\n", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http request failed with status code: %d\n", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w\nk", err)
	}

	return body, nil
}

func fetchWeather(apiKey string, city string, client *http.Client) (WeatherData, error) {
	url := buildURL(apiKey, city)
	weather, err := getWeather(url, client)
	if err != nil {
		return WeatherData{}, fmt.Errorf("failed to get weather data: %w\n", err)
	}
	weatherData, err := decodeWeather(weather)
	if err != nil {
		return WeatherData{}, fmt.Errorf("failed to decode weather data: %w\n", err)
	}
	return weatherData, nil
}
