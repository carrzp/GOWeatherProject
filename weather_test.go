package main

import (
	"testing"
)

func TestDecodeWeather(t *testing.T) {
	sampleJSON := []byte(`{
        "current": {
            "temp_f": 72.5,
            "condition": {
                "text": "Partly cloudy"
            }
        },
        "forecast": {
            "forecastday": [
                {
                    "day": {
                        "maxtemp_f": 78.0,
                        "mintemp_f": 55.0,
                        "daily_chance_of_rain": 40
                    }
                }
            ]
        }
    }`)

	result, err := decodeWeather(sampleJSON)
	if err != nil {
		t.Fatalf("failed to decode json: %v", err)
	}
	if result.Current.TempF != 72.5 {
		t.Errorf("expected %.1f, got %.1f", 72.5, result.Current.TempF)
	}
	if len(result.Forecast.ForecastDay) == 0 {
		t.Fatalf("expected a value > 0, got %d", len(result.Forecast.ForecastDay))
	}
	if result.Forecast.ForecastDay[0].Day.MaxTempF != 78.0 {
		t.Errorf("expected %.1f, got %.1f", 78.0, result.Forecast.ForecastDay[0].Day.MaxTempF)
	}
}

func TestDecodeWeatherMalformed(t *testing.T) {
	malJSON := "{\"current\": {\"temp_f\": 72.5"

	result, err := decodeWeather([]byte(malJSON))
	if err == nil {
		t.Errorf("expected an error, got none")
	}
	if result.Current.TempF != 0 {
		t.Errorf("expected %.1f: got %v", 0.0, result.Current.TempF)
	}
	if len(result.Forecast.ForecastDay) != 0 {
		t.Errorf("expected %d, got %d", 0, len(result.Forecast.ForecastDay))
	}
}

func TestDecodeWeatherMissingForecast(t *testing.T) {
	incomJSON := []byte(`{
        "current": {
            "temp_f": 72.5
        },
        "forecast": {
            "forecastday": []
        }
    }`)
	_, err := decodeWeather(incomJSON)
	if err == nil {
		t.Fatal("expected error for missing forecast data, got nil")
	}

}
