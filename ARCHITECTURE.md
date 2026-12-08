# GoWeather Architecture and Technical Design

## Guiding principle

One Go CLI executable, one active city, no GUI or elaborate framework. Files share `package main`. Keep I/O, parsing, orchestration, and presentation distinct where useful, without creating abstractions solely for their own sake.

## Responsibilities and flow

1. `main()` loads configuration, validates API key, creates one `http.Client` (10-second timeout), initializes `AppState`, and invokes `runApp()`.
2. `runApp()` owns the navigation loop and interprets selections.
3. `showMenu(title string, options []string) (int, error)` displays and validates options, reprompting for routine invalid input. Only exceptional terminal read errors propagate.
4. API retrieval builds a request for the chosen location, checks HTTP status, reads body, and returns raw `[]byte` or `error`.
5. `decodeWeather(data []byte) (WeatherData, error)` uses `encoding/json`, then required-field validation (possibly a separate helper).
6. Controller commits city, decoded weather, and retrieval timestamp together only on success.
7. Display logic formats one metric or a complete report from the in-memory state. Refresh reruns retrieval for the active city.

## Suggested file organization (not mandatory)

| File | Responsibility |
|---|---|
| `main.go` | Startup and initialization |
| `api.go` | URL/request construction, HTTP client use, response/error handling |
| `weather.go` | Weather structs, JSON decoding and validation |
| `menu.go` | Reusable menus and input validation |
| `display.go` | Weather report formatting |
| `app.go` | `AppState` and `runApp()` workflow (may live in `main.go` if small) |
| `*_test.go` | Tests adjacent to the code they exercise |

Existing files are `main.go`, `api.go`, `go.mod`, and `.gitignore`; the rest are planned, not yet created.

## Data model

- `City`: name, state, and API query identifier. Store five cities in a slice; derive menu display strings from it.
- `WeatherData`: nested structs reflecting only relevant portions of the WeatherAPI.com forecast response, using JSON tags. Do not model unused fields.
- `AppState`: active city, weather data, last successful retrieval time; optionally an explicit loaded flag to distinguish uninitialized state.
- Pointer to `AppState` is appropriate for mutating existing state. Avoid updating fields until all steps succeed.

Exact struct fields and JSON tags are **pending verification against a real forecast response**. Current prototype uses `current.json`, which does not supply all daily forecast requirements; plan to use the appropriate forecast endpoint.

## Planned interfaces

```go
func getWeather(url string) ([]byte, error)
func decodeWeather(data []byte) (WeatherData, error)
func showMenu(title string, options []string) (int, error)
```

These are design-level signatures, not completed code. The HTTP retrieval function may evolve to accept an `*http.Client` or a client-containing struct to support reuse and testing. Do not introduce a global mutable client merely to preserve the provisional signature.

## Standard libraries and dependency

- `net/http`: API requests and configurable HTTP client.
- `net/url`: safe query parameter construction; avoid manual concatenation for city names and credentials.
- `encoding/json`: `json.Unmarshal` from raw `[]byte`.
- `os`: environment variables and exit behavior.
- `fmt`, `bufio`, `strconv`, `strings`: terminal interaction and formatting as needed.
- `time`: HTTP timeout and last retrieval timestamp.
- `testing`, `net/http/httptest`: automated tests.
- `github.com/joho/godotenv`: planned local `.env` loader; honor already-set environment variables.

## Error boundaries

- Startup configuration error: explain and exit nonzero.
- Invalid menu selection: explain and reprompt in menu.
- API HTTP/network/timeout error: return contextual error; controller reports and offers appropriate recovery.
- Malformed JSON or missing required fields: return error; do not corrupt active state.
- Never include the API key or full credential-bearing URL in errors/logs.

## Open technical checks

1. Confirm WeatherAPI.com forecast endpoint, required JSON paths, precipitation probability field, and account access.
2. Choose exact API location query identifiers for the five cities.
3. Decide how to distinguish absent JSON numeric fields from genuine zero values (e.g., pointer fields or explicit presence validation).
4. Determine graceful handling of terminal EOF/interrupt during menus.
5. Confirm the minimal design for injecting an HTTP client or local test server.

These are implementation details to resolve during Milestone 1/2, not reasons to expand the project scope.
