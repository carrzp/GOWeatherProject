# GoWeather

A lightweight, interactive command-line weather application written in **Go**. GoWeather uses [WeatherAPI.com](https://www.weatherapi.com/) to show a quick snapshot of today's weather for a selection of US cities.

I built this as a self-guided project for **Boot.dev** to practice taking an idea from initial API experimentation through implementation, testing, and a finished CLI.

## Features

- Select from five predefined cities: **Columbus, OH; Seattle, WA; Austin, TX; Miami, FL; Denver, CO**.
- View individual measurements or a complete daily report:
  - Current temperature (°F)
  - Today's high and low (°F)
  - Daily chance of rain (%)
  - Current weather conditions
- Switch cities, request another measurement, or refresh the current city's weather without restarting.
- Reuse downloaded weather data in memory when viewing another measurement; refresh and city changes request new data.
- See when the data was last retrieved.
- Recover from invalid menu selections and handle API/decoding errors.

## Requirements

- [Go](https://go.dev/dl/) installed
- A [WeatherAPI.com](https://www.weatherapi.com/) API key
- Internet access for live weather requests

## Getting started

1. Clone the repository and enter the project directory:

   ```bash
   git clone https://github.com/carrzp/getapi.go.git
   cd getapi.go
   ```

2. Create a `.env` file in the project root:

   ```dotenv
   WEATHER_API_KEY=your_weatherapi_key_here
   ```

   Keep this file private. It should be excluded by `.gitignore`.

3. Download the Go module dependencies and run the application:

   ```bash
   go mod download
   go run .
   ```

   GoWeather uses `github.com/joho/godotenv` to load local configuration. The application also reads the key from the process environment.

## Using GoWeather

1. Read the welcome screen and press **Enter**.
2. Choose a city by entering its menu number.
3. Choose one weather measurement or the complete report.
4. Use the navigation menu to view another measurement, change cities, refresh the weather, or exit.

A complete report includes output similar to this **illustrative example**:

```text
Complete Weather Report: Columbus, OH

Current Temperature: 42.5°F
Today's High: 46.0°F
Today's Low: 31.0°F
Chance of Rain: 20%
Current Conditions: Partly cloudy

Weather retrieved: Dec 19, 2026 at 2:04 PM
```

Actual values come from the live API and will vary.

## Testing

Run the automated test suite:

```bash
go test ./...
```

For individual test results:

```bash
go test -v ./...
```

The project includes tests for HTTP responses and timeouts, configuration loading, JSON decoding and validation, and menu input handling. Tests use local HTTP servers and sample data rather than depending on live weather conditions.

## Project structure

| File | Responsibility |
|---|---|
| `main.go` | Startup, initial city selection, and application initialization |
| `api.go` | URL construction, HTTP retrieval, and weather fetching |
| `config.go` | API key loading and validation |
| `weather.go` | Weather data structs, JSON decoding, and validation |
| `menu.go` | Welcome screen and reusable menu input |
| `display.go` | Individual measurements and complete weather report |
| `app.go` | Application state, navigation, city switching, and refresh |
| `*_test.go` | Automated tests |

## Design notes

- Uses the WeatherAPI.com **forecast** endpoint with `days=1`.
- Decodes only the JSON fields needed for the daily snapshot.
- Uses pointers for required numeric fields so missing data is distinguishable from valid zero values.
- Updates active weather data only after retrieval and decoding succeed, preserving the previous report if a refresh or city switch fails.
- Uses one HTTP client with a 10-second timeout and separates fetching, decoding, presentation, and navigation.

## Scope

GoWeather is intentionally small: a terminal-only learning project with predefined locations. It does not include a GUI, custom city entry, automatic refresh, historical comparisons, or a multi-city cache.

## Learning outcomes

This project gave me hands-on practice with Go's `net/http`, `encoding/json`, structs and pointers, error handling, slices, interfaces, CLI input, dependency injection, unit testing with `testing` and `httptest`, and incremental refactoring.

---

Built as a self-guided **Boot.dev** Go project.
