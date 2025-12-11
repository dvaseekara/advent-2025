package day2

import (
	"testing"
)

func TestSolve(t *testing.T) {
	solution, err := Solve("problemcase")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "4174379265"
	if solution != expected {
		t.Errorf("Expected solution %s, got %s", expected, solution)
	}
}

func TestMultival(t *testing.T) {
	solution := multival("565656")
	expected := true
	if solution != expected {
		t.Errorf("Expected solution %v, got %v", expected, solution)
	}
}
