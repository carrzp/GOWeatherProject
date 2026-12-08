# GoWeather Decision Log

Decisions were made during project discovery, requirements, architecture, and technical design. Revisit them only when new evidence justifies it.

| ID | Decision | Reason |
|---|---|---|
| DD-01 | Separate HTTP retrieval from JSON decoding. | Independent testing and clear responsibilities. |
| DD-02 | Return contextual errors from functions that can fail. | Caller decides how to respond. |
| DD-03 | Controller owns recovery and user-facing errors. | Lower-level code remains independent of menus. |
| DD-04 | Multiple cohesive files under one `package main`. | Easy navigation without premature packages. |
| DD-05 | Represent current application state with a struct. | Keep related state together. |
| DD-06 | One active city; use pointer when updating state. | Simple mutation without multi-city cache. |
| DD-07 | Commit new state only after successful fetch, decode, validation. | Prevent mismatched city/data and data loss. |
| DD-08 | `runApp()` owns main navigation loop. | Centralized coordination. |
| DD-09 | Menu handles routine invalid input and reprompts. | Keeps controller simple. |
| DD-10 | Reusable menu function takes title and string options. | Avoid duplicate input logic. |
| TD-01 | HTTP function returns `[]byte, error`. | Preserve raw body for separate decoding. |
| TD-02 | Decoder returns `WeatherData, error`. | Typed response and explicit failure. |
| TD-03 | Use `encoding/json`. | Standard Go JSON support. |
| TD-04 | Use `json.Unmarshal`. | Response already held as `[]byte`. |
| TD-05 | Nested response structs with only needed fields. | Match API JSON while limiting complexity. |
| TD-06 | Keep weather structs and decoder in `weather.go`. | Cohesive related code. |
| TD-07 | Reuse one `http.Client` with 10-second timeout. | Resource reuse and bounded waits. |
| TD-08 | `main()` initializes configuration, client, and state. | Separate startup from application loop. |
| TD-09 | Conventional `.env` with `WEATHER_API_KEY`; planned `godotenv`. | Learn normal configuration practices; avoid committed secrets. |
| TD-10 | Use lightweight TDD with manual end-to-end verification. | Learn requirements-to-tests and enforce scope. |

## Confirmed scope choices

- Terminal only, five predefined cities, one active city's data.
- Current temperature, daily high/low, precipitation probability, and current conditions.
- Individual metric or complete report, manual refresh, navigation until exit.
- No automatic refresh, custom locations, multi-city cache, historical/pollen data, or distribution package.

## Assumptions and unresolved questions

- **API response:** Exact forecast fields and subscription access not yet verified.
- **Precipitation:** Confirm which forecast probability value best represents today's chance of precipitation and label it accurately.
- **City queries:** Verify API identifiers for each predefined city.
- **Configuration:** Decide whether a missing `.env` is acceptable when the environment variable is already present (recommended: yes).
- **UI behavior:** Final menu wording and EOF handling can be settled during implementation.
- **Submission:** Boot.dev review expectations beyond code submission are not confirmed.

## Guardrails

Prefer the smallest change that satisfies a test. Avoid new layers, interfaces, packages, or dependencies unless a concrete problem requires them. Keep this log updated if decisions change.
