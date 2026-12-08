package main

import (
	"fmt"
)

func main() {
	url := buildURL()

	weather := getWeather(url)

	fmt.Println(weather)
}
