package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	url := buildURL()

	weather, err := getWeather(url, client)
	if err != nil {
		fmt.Printf("failed to get weather data %v", err)
		return
	}

	fmt.Println(string(weather))
}
