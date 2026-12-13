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
