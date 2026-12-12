package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAPIKeyMissing(t *testing.T) {
	t.Setenv("WEATHER_API_KEY", "")

	result, err := loadAPIKey("")
	if err == nil {
		t.Error("expected error got none")
	}
	if result != "" {
		t.Errorf("expected \"\", got %s", result)
	}

}

func TestLoadAPIKeySuccess(t *testing.T) {
	t.Setenv("WEATHER_API_KEY", "test123")

	result, err := loadAPIKey("")
	if err != nil {
		t.Errorf("error loading APIKey: %v", err)
	}
	expected := "test123"

	if result != expected {
		t.Errorf("expected %q but got %q", expected, result)
	}
}

func TestLoadAPIKeyFromFile(t *testing.T) {
	tempDir := t.TempDir()
	data := "WEATHER_API_KEY=test123"
	envPath := filepath.Join(tempDir, ".env")

	err := os.WriteFile(envPath, []byte(data), 0600)
	if err != nil {
		t.Fatalf("failed to create test .env file: %v", err)
	}

	result, err := loadAPIKey(envPath)
	if err != nil {
		t.Fatalf("failed to load APIkey: %v", err)
	}
	expected := "test123"
	if result != expected {
		t.Errorf("expected %q but got %q", expected, result)
	}
}
