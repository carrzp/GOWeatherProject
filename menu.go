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
		fmt.Printf("error reading input: %v", err)
	}
}

func showMenu(title string, options []string, input io.Reader) (int, error) {
	fmt.Println(title)
	for index, option := range options {
		fmt.Printf("%d. %s\n", index+1, option)
	}

	reader := bufio.NewReader(input)
	result, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	number, err := strconv.Atoi(strings.TrimSpace(result))
	if err != nil {
		return 0, err
	}
	if number < 1 || number > len(options) {
		return 0, fmt.Errorf("Invalide selection: %d. Choose an option between 1 and %d", number, len(options))
	}

	return number, nil
}
