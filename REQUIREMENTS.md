# GoWeather Requirements

## Project charter

**Problem:** Build a simple, usable terminal weather snapshot app while practicing independent Go software development.

**User:** Project author only. **Review audience:** Boot.dev code reviewers; live demonstration may not be required (not confirmed).

**Success:** A functioning, understandable, tested and documented application, built primarily by the learner, with clear explanations of design decisions.

## Functional requirements (initial release)

| ID | Requirement | Acceptance evidence |
|---|---|---|
| FR-01 | Display five predefined city choices. | User can choose any listed city by number. |
| FR-02 | Retrieve current temperature, today's high and low, daily precipitation probability, and current conditions. | All five values available for selected city; units and time context labeled. |
| FR-03 | Allow selection of each individual metric or a complete report. | Six data-display choices work. |
| FR-04 | Keep application running until explicit exit. | Can change metric, city, refresh, or exit without restart. |
| FR-05 | Explain errors and return to a usable step. | Invalid selections reprompt; API failures don't crash application. |
| FR-06 | Reuse weather data in memory for repeated metric selections. | No additional HTTP call for a different metric in same city. |
| FR-07 | Offer manual refresh. | Successful refresh replaces data and retrieval timestamp; failed refresh retains old valid data. |
| FR-08 | Store only one active city's weather. | Switching cities fetches new data; switching back fetches again. |
| FR-09 | Show a concise welcome and process overview. | Startup tells user the steps and how to begin. |
| FR-10 | Validate menu input dynamically. | Out-of-range, nonnumeric and empty input explained and reprompted. |

**Proposed initial cities:** Columbus, OH; New York, NY; Miami, FL; Denver, CO; Seattle, WA.

## Nonfunctional requirements

- **NFR-01 Credentials:** Read `WEATHER_API_KEY` from environment; support local `.env`; exclude `.env` from version control. Never print the key.
- **NFR-02 Startup:** Missing/empty key produces a clear message and nonzero exit. A present but invalid key is a runtime API error.
- **NFR-03 Reliability:** Use one reusable HTTP client with a 10-second timeout; handle network, HTTP status, malformed JSON, and missing required fields.
- **NFR-04 Testability:** Test decoding and validation with fixed JSON samples, no live network; use Go `testing` package.
- **NFR-05 Maintainability:** Small, cohesive files in `package main`; standard library preferred except a lightweight `.env` loader.
- **NFR-06 Data integrity:** Update active city/weather/timestamp together only after successful fetch, decode, and validation.
- **NFR-07 Transparency:** Display when data was last retrieved, and distinguish current conditions from today's forecast.

## Scope and priority

**Must:** FR-01 through FR-10; NFR-01 through NFR-07, with tests of key logic.

**Should:** Friendly report formatting and meaningful messages for HTTP/API failures.

**Could (later):** More cities or alternate units.

**Won't have yet:** Free-form city entry, GUI, automatic refresh, multi-city caching, detailed meteorology, historical comparisons, distribution packaging.

## Business rules and edge cases

- Menu errors are handled inside the menu; exceptional input read failures propagate to controller.
- API/network/decoding errors are returned to controller, which chooses recovery path.
- Preserve existing state on failed city switch or refresh; if no valid state exists, return to city selection or allow retry.
- Valid JSON may omit required fields; validation must detect this rather than interpreting zero values as valid by default.
- Forecast endpoint and daily precipitation field availability may depend on WeatherAPI.com response/plan; verify before finalizing model.

## Testing and acceptance

- Unit tests: menu selection parsing/range checks, JSON decoding, required-field validation, weather formatting, and state-update behavior.
- HTTP behavior: use a local test server or injected client to simulate status codes and failures, not a live external service.
- Manual end-to-end: startup, choose city, choose each metric, complete report, refresh, switch city, invalid input, exit.
- Run `go test ./...` before submission; verify `.env` is not tracked.
