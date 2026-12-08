# GoWeather Development Roadmap

## Method

Use lightweight test-driven development: **Red → Green → Refactor** for testable behaviors. Write one small failing test, implement only enough to pass, then improve structure without changing behavior. Test HTTP interactions using local fixtures/servers; manually test full CLI flows. Do not let TDD become a reason to overengineer trivial startup code.

## Milestone 1: API Foundation

**Objective:** Refactor existing proof of concept into reliable forecast retrieval.

- Preserve current `main.go` and `api.go` as starting material.
- Replace raw-key file approach with conventional `.env` / `WEATHER_API_KEY` setup and `.env.example`.
- Create and reuse one timeout-configured HTTP client.
- Move from hardcoded Delaware `current.json` request to a forecast request for a selected/predefined location (initially one city is sufficient).
- Return `[]byte, error`, validate HTTP status, and avoid leaking key in error text.
- Confirm endpoint, forecast fields, and API plan access.

**Acceptance:** Valid configuration retrieves a forecast response; missing key fails at startup; request failure returns an error; no credentials in tracked files. **Tests:** Use `httptest` for successful and unsuccessful HTTP responses; manual live smoke test.

## Milestone 2: Weather Processing

**Objective:** Convert JSON to reliable typed data.

- Define only needed nested structs in `weather.go`.
- Implement `decodeWeather(data []byte) (WeatherData, error)` using `json.Unmarshal`.
- Validate essential fields and ensure daily/current values have clear meanings.

**Acceptance:** All five metrics are accessible from a real response; valid sample JSON decodes; malformed JSON and missing required fields fail with meaningful errors. **Tests:** Fixed JSON fixtures; no external API calls.

## Milestone 3: Testing Foundation

**Objective:** Expand and organize repeatable automated tests.

- Add tests for weather formatting, validation edge cases, and failure behavior.
- Use table-driven tests where they make cases easier to compare.
- Verify `go test ./...` passes offline.

**Acceptance:** Key decoding, validation, and request failures are covered; tests are deterministic. **Note:** Tests begin in Milestones 1 and 2; this milestone strengthens coverage rather than starting it.

## Milestone 4: CLI Interface

**Objective:** Create a usable terminal experience independent of the live API.

- Welcome message with concise workflow roadmap.
- Reusable `showMenu` and predefined city/metric options.
- Validate out-of-range, nonnumeric, and empty input; reprompt.
- Add navigation choices for another metric, another city, refresh, and exit.

**Acceptance:** Menus work with placeholder data; invalid inputs never crash or incorrectly advance. **Tests:** Parsing/selection logic; manual terminal walkthrough.

## Milestone 5: Application Integration

**Objective:** Connect menu selections to weather retrieval, processing, and state.

- `runApp()` owns the loop and coordinates components.
- Store one active city's weather and last successful retrieval timestamp.
- Display selected metric or full report without re-fetching.
- Switching cities fetches new data and only commits on success.

**Acceptance:** Complete city-to-report flow works; repeated metric selection uses cached in-memory data; failed city change retains prior valid state. **Tests:** State transitions with controlled/fake responses; manual end-to-end.

## Milestone 6: Refresh, Recovery, and Submission

**Objective:** Finish a robust, understandable project.

- Add manual refresh; preserve last valid data on failure.
- Review user-facing error messages and timestamp display.
- Run all tests, format code, manually exercise expected and failure paths.
- Update README to reflect actual commands and implementation, remove stale statements, verify `.gitignore` and Git diff.

**Acceptance:** Refresh succeeds and failure recovers; `go test ./...` passes; README accurately describes usage; no secrets committed; code is ready for Boot.dev review.

## First development session checklist

1. Open existing source files and read the Milestone 1 acceptance criteria.
2. Confirm the actual forecast response and fields needed.
3. Select the smallest testable change (for example HTTP status handling).
4. Write a failing test; run it; implement; rerun; refactor.
5. Commit a small, working increment with a descriptive message.

## Definition of done for every milestone

- Behavior meets listed acceptance criteria.
- Tests for new testable logic pass; relevant manual behavior verified.
- Errors are handled at the correct layer.
- No credentials are exposed.
- Learner can explain the code and its tradeoffs.
