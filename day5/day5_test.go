package day5

import (
	"adventutils"
	"fmt"
	"testing"
)

func TestSolve(t *testing.T) {
	solution, err := Solve("problemcase")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := 14
	if solution != expected {
		t.Errorf("Expected solution %d, got %d", expected, solution)
	}
}

func TestSortArray(t *testing.T) {
	filePath := fmt.Sprintf("../day5/%s.txt", "testcase")

	lines, _ := adventutils.ReadFileLines(filePath)

	min, max, ranges, items := sortArray(lines)

	expectedMin := 1
	expectedMax := 32
	expectedRangesLen := 4
	expectedItemLen := 6

	if expectedMin != min {
		t.Errorf("Expected min %d, got %d", expectedMin, min)
	}

	if expectedMax != max {
		t.Errorf("Expected max %d, got %d", expectedMax, max)
	}

	if expectedRangesLen != len(ranges) {
		t.Errorf("Expected RangesLen %d, got %d", expectedRangesLen, len(ranges))
	}

	if expectedItemLen != len(items) {
		t.Errorf("Expected RangesIItemsLentems %d, got %d", expectedItemLen, len(items))
	}
}
