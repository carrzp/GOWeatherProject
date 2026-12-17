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
	if result.Current.TempF == nil {
		t.Fatalf("current Tempf is nil")
	}
	if *result.Current.TempF != 72.5 {
		t.Errorf("expected %.1f, got %.1f", 72.5, *result.Current.TempF)
	}
	if len(result.Forecast.ForecastDay) == 0 {
		t.Fatalf("expected a value > 0, got %d", len(result.Forecast.ForecastDay))
	}
	if result.Forecast.ForecastDay[0].Day.MaxTempF == nil {
		t.Fatal("MaxTempF is nil")
	}
	if *result.Forecast.ForecastDay[0].Day.MaxTempF != 78.0 {
		t.Errorf("expected %.1f, got %.1f", 78.0, *result.Forecast.ForecastDay[0].Day.MaxTempF)
	}

}

func TestDecodeWeatherMalformed(t *testing.T) {
	malJSON := "{\"current\": {\"temp_f\": 72.5"

	result, err := decodeWeather([]byte(malJSON))
	if err == nil {
		t.Errorf("expected an error, got none")
	}
	if result.Current.TempF != nil {
		t.Errorf("expected nil temperature after decoding failure")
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

func TestDecodeWeatherMissingDailyValue(t *testing.T) {
	badJSON := []byte(`{
        "current": {
            "temp_f": 72.5
        },
        "forecast": {
            "forecastday": [
                {
                    "day": {}
                }
            ]
        }
    }`)

	_, err := decodeWeather(badJSON)
	if err == nil {
		t.Fatal("expected error for missing daily values, got nil")
	}
}

func TestDecodeWeatherMissingCurrent(t *testing.T) {
	badJSON := []byte(`{
        "current": {},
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

	_, err := decodeWeather(badJSON)
	if err == nil {
		t.Fatal("expected error for missing current object, got nil")
	}
}

func TestDecodeWeatherZeroValues(t *testing.T) {
	goodJSON := []byte(`{
        "current": {
            "temp_f": 0,
            "condition": {
                "text": "Clear"
            }
        },
        "forecast": {
            "forecastday": [
                {
                    "day": {
                        "maxtemp_f": 0,
                        "mintemp_f": -10,
                        "daily_chance_of_rain": 0
                    }
                }
            ]
        }
    }`)

	result, err := decodeWeather(goodJSON)
	if err != nil {
		t.Fatalf("no error expected decoding a valid 0")
	}
	if result.Current.TempF == nil {
		t.Fatalf("current weather is nill")
	}
	forecastDay := result.Forecast.ForecastDay[0].Day
	if forecastDay.MaxTempF == nil || forecastDay.MinTempF == nil || forecastDay.RainChanceDay == nil {
		t.Fatalf("a daily measurement is nil")
	}
	if *forecastDay.MaxTempF != 0 || *forecastDay.MinTempF != -10 || *forecastDay.RainChanceDay != 0 || *result.Current.TempF != 0 {
		t.Errorf("expected 0, -10, 0, 0, got %.1f, %.1f, %d, %.1f", *forecastDay.MaxTempF, *forecastDay.MinTempF, *forecastDay.RainChanceDay, *result.Current.TempF)
	}
}
