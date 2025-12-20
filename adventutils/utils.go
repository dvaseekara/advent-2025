package adventutils

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func ReadFileLines(fileName string) ([]string, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return lines, nil
}

func numerizeArray(arr [12]int) float64 {
	sum := float64(0)
	for i, val := range arr {
		sum += math.Pow10(11-i) * float64(val)
	}
	return sum
}
