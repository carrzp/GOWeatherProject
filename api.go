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

func getWeather(url string, client *http.Client) ([]byte, error) {

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("http Request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}
