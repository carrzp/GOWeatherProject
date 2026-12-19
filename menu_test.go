package main

import (
	"strings"
	"testing"
)

func TestShowMenuValidSelection(t *testing.T) {
	cities := []string{
		"Columbus",
		"Seattle",
		"Austin",
	}

	input := strings.NewReader("2\n")

	result, err := showMenu("Select a city", cities, input)
	if err != nil {
		t.Fatalf("unexpected error reading menu selection: %v", err)
	}
	if result != 2 {
		t.Errorf("expected 2, got %d", result)
	}
}

func TestShowMenuInvalidThenValid(t *testing.T) {
	cities := []string{
		"Columbus",
		"Seattle",
		"Austin",
	}
	reader := strings.NewReader("99\n2\n")
	result, err := showMenu("Select a city", cities, reader)
	if err != nil {
		t.Fatalf("unexpected error reading menu selection: %v", err)
	}
	if result != 2 {
		t.Errorf("Invalid selection: %d. Choose an option between 1 and %d", result, len(cities))
	}
}

func TestShowMenuNonNumericThenValid(t *testing.T) {
	cities := []string{
		"Columbus",
		"Seattle",
		"Austin",
	}
	reader := strings.NewReader("Hello\n2\n")
	result, err := showMenu("Select a city", cities, reader)
	if err != nil {
		t.Fatalf("expected error reading menu selection: %v", err)
	}
	if result != 2 {
		t.Errorf("expected selection: 2, got %d", result)
	}
}

func TestShowMenuEmptyThenValid(t *testing.T) {
	cities := []string{
		"Columbus",
		"Seattle",
		"Austin",
	}
	reader := strings.NewReader("\n2\n")
	result, err := showMenu("Select a city", cities, reader)
	if err != nil {
		t.Fatalf("unexpected error reading menu selection: %v", err)
	}
	if result != 2 {
		t.Errorf("expected selection: 2, got %d", result)
	}
}