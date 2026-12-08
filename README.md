# GoWeather

A small, terminal-only Go weather application built as a self-guided Boot.dev project. It retrieves a practical snapshot of today's weather from WeatherAPI.com for one of five predefined US cities.

## Purpose

Practice taking a software project from discovery through implementation, testing, documentation, and submission. The goal is independent engineering judgment, not feature count.

## Planned experience

1. Read a brief welcome message and workflow overview.
2. Choose one of five cities.
3. Choose current temperature, today's high, today's low, chance of precipitation, current conditions, or a complete report.
4. View results; choose another measurement or city, manually refresh, or exit.
5. Invalid input is explained and reprompted. Failed requests preserve the last valid weather state.

Initial cities: Columbus OH; New York NY; Miami FL; Denver CO; Seattle WA. These are proposed defaults, not API identifiers yet.

## Status

**Planning complete; implementation pending.** Existing prototype consists of `main.go` and `api.go`: it reads a raw key from `WEATHER_API_KEY.env`, requests `current.json` for Delaware, OH, and prints the response. Preserve this as a starting point and refactor incrementally. Do not mistake the planned features below for implemented functionality.

## Planned setup

- Go installed and a working Go module (`go.mod` already exists).
- A WeatherAPI.com API key.
- Create `.env` from `.env.example` and set `WEATHER_API_KEY`.
- Keep `.env` out of Git; verify `.gitignore`.
- Planned dependency: `github.com/joho/godotenv` for local `.env` loading. Environment variables already set in the shell should also work.
- After implementation: run with `go run .` and tests with `go test ./...`.

Do not commit a real API key, include it in logs, or put it in a URL printed to the terminal.

## Scope

No GUI, custom location entry, multi-city cache, historical comparisons, pollen detail, installer, or multi-user support. Forecast field availability and exact WeatherAPI.com JSON mappings must be checked during Milestone 1.

## Project documents

- [Requirements](REQUIREMENTS.md)
- [Architecture](ARCHITECTURE.md)
- [Roadmap](ROADMAP.md)
- [Decision log](DECISIONS.md)
- [Development mentoring guide](MENTORING.md)

## Handoff to implementation session

Start with Milestone 1 in `ROADMAP.md`. Review existing `main.go` and `api.go` first. Write one small failing test for a testable behavior, implement the minimum change, then refactor. Work one problem at a time and let the learner author the code.
