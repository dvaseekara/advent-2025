package day1

import (
	"testing"
)

func TestSolve(t *testing.T) {
	solution, err := Solve("problemcase")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "3"
	if solution != expected {
		t.Errorf("Expected solution %s, got %s", expected, solution)
	}
}
