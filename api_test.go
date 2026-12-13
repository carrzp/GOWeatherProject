package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetWeatherServerError(t *testing.T) {
	serverTest := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}),
	)
	defer serverTest.Close()

	body, err := getWeather(serverTest.URL, serverTest.Client())
	if err == nil {
		t.Error("expected an error for http 500, but got nil")
	}
	if body != nil {
		t.Error("body should be empty, got a return value")
	}
}

func TestSuccessStatusCode(t *testing.T) {
	codeTest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"temperature":72}`)) }))
	defer codeTest.Close()

	body, err := getWeather(codeTest.URL, codeTest.Client())
	if err != nil {
		t.Fatalf("got an error: %v", err)
	}
	expected := `{"temperature":72}`
	if string(body) != expected {
		t.Errorf("expected %s and got %s", expected, string(body))
	}
}

func TestGetWeatherTimeout(t *testing.T) {
	testclient := &http.Client{
		Timeout: 1 * time.Second,
	}
	timeTest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer timeTest.Close()

	body, err := getWeather(timeTest.URL, testclient)
	if err == nil {
		t.Error("should have gotten a timeout error, received none")
	}
	if body != nil {
		t.Errorf("body should be nil, received: %v", body)
	}
}

func TestBuildURL(t *testing.T) {
	city := "New York, NY"
	testAPI := "test123"
	result := buildURL(testAPI, city)
	if !strings.Contains(result, "key=test123") {
		t.Errorf("expected %s, got %s", testAPI, result)
	}
	expectedparam := "/v1/forecast.json"
	if !strings.Contains(result, expectedparam) {
		t.Errorf("expected %s, got %s", expectedparam, result)
	}
	expectedq := "q=New+York%2C+NY"
	if !strings.Contains(result, expectedq) {
		t.Errorf("expected %s, got %s", expectedq, result)
	}
	expecteddays := "days=1"
	if !strings.Contains(result, expecteddays) {
		t.Errorf("expected %s, got %s", expecteddays, result)
	}

}
