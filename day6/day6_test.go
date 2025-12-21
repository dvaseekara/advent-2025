package day6

import (
	"testing"
)

func TestSolve(t *testing.T) {
	solution, err := Solve("problemcase")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := 3263827
	if solution != expected {
		t.Errorf("Expected solution %d, got %d", expected, solution)
	}
}
