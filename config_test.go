package main

import (
	"testing"
)

func TestLoadAPIKeyMissing(t *testing.T) {
	t.Setenv("WEATHER_API_KEY", "")

	result, err := loadAPIKey()
	if err == nil {
		t.Error("expected error got none")
	}
	if result != "" {
		t.Errorf("expected \"\", got %s", result)
	}

}
