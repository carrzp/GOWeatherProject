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
