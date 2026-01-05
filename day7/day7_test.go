package day7

import (
	"testing"
)

func TestSolve(t *testing.T) {
	solution, err := Solve("testcase")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := 21
	if solution != expected {
		t.Errorf("Expected solution %d, got %d", expected, solution)
	}
}
