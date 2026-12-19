package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func showWelcome() {
	fmt.Print(`
===========================
    Welcome to GOWeather
===========================

Get a quick snapshot of today's
weather across the United States.

Here's how it works:

1. Select a city.
2. Choose your weather information.
3. View your weather report.
4. Explore more or exit.

Press ENTER to continue...	

	`)

	reader := bufio.NewReader(os.Stdin)
	_, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("error reading input: %v\n", err)
	}
}

func showMenu(title string, options []string, input io.Reader) (int, error) {
	
	reader := bufio.NewReader(input)

	for {
		fmt.Println(title)
		for index, option := range options {
			fmt.Printf("%d. %s\n", index+1, option)
		}
			result, err := reader.ReadString('\n')
		if err != nil {
			return 0, err
		}
		number, err := strconv.Atoi(strings.TrimSpace(result))
		if err != nil {
			fmt.Printf("failed to convert %s to int\n", result)
			continue
		}
		if number < 1 || number > len(options) {
			fmt.Printf("Invalid selection: %d. Choose an option between 1 and %d\n", number, len(options))
			continue
		}
		fmt.Println()
		return number, nil
	}
}

func getWeatherOptions() []string {
	return []string{
		"Current Temperature",
		"Today's High",
		"Today's Low",
		"Chance of Rain",
		"Current Conditions",
		"Complete Weather Report",
	}
}

