package day1

import (
	"adventutils"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Solve(fileName string) (string, error) {
	filePath := fmt.Sprintf("./day1/%s.txt", fileName)
	reads, err := adventutils.ReadFileLines(filePath)

	if err != nil {
		return "", err
	}

	solution := algorithmLogic(reads)
	// for index, value := range reads {
	// 	fmt.Printf("Index: %d, Value: %s\n", index, value)
	// }

	if solution == "" {
		return "", errors.New("no solution found")
	}

	return solution, nil
}

func algorithmLogic(lines []string) string {
	// Count Zeros
	// Start at 0
	// Parse each line and increment or dercrement based on direction and number
	// Keep a counter for when the pointer is at 0
	// once done with array return counter as string

	count := 0
	value := 50
	for _, line := range lines {
		if strings.Contains(line, "L") {
			dec, _ := strconv.Atoi(strings.Split(line, "L")[1])
			for dec > 100 {
				dec -= 100
				count++
			}
			isvaulezero := value == 0
			value -= dec
			if value < 0 {
				value = 100 + value
				if !isvaulezero {
					count++
				}
			}
		}
		if strings.Contains(line, "R") {
			inc, _ := strconv.Atoi(strings.Split(line, "R")[1])
			for inc > 100 {
				inc -= 100
				count++
			}
			value += inc
			if value > 99 {
				value = value - 100
				if value != 0 {
					count++
				}
			}
		}

		if value == 0 {
			count++
		}
	}
	return strconv.Itoa(count)
}
