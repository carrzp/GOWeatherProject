package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetWeatherServerError(t *testing.T) {
	serverTest := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}),
	)
	defer serverTest.Close()

	body, err := getWeather(serverTest.URL)
	if err == nil {
		t.Error("expected an error for http 500, but got nil")
	}
	if body != nil {
		t.Error("body should be empty, got a return value")
	}
}

func TestSuccessStatusCode(t *testing.T) {
	codeTest := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"temperature":72}`))
		}),
	)
	defer codeTest.Close()

	body, err := getWeather(codeTest.URL)
	if err != nil {
		t.Fatalf("got an error: %v", err)
	}
	expected := `{"temperature":72}`
	if string(body) != expected {
		t.Errorf("expected %s and got %s", expected, string(body))
	}
}
