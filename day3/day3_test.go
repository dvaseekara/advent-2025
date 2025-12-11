package day3

import (
	"testing"
)

func TestSolve(t *testing.T) {
	solution, err := Solve("problemcase")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "3121910778619"
	if solution != expected {
		t.Errorf("Expected solution %s, got %s", expected, solution)
	}
}
