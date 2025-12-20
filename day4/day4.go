package day4

import (
	"adventutils"
	"errors"
	"fmt"
)

func Solve(fileName string) (int, error) {
	fmt.Println("Solving Day 4 Problem")
	filePath := fmt.Sprintf("../day4/%s.txt", fileName)
	reads, err := adventutils.ReadFileLines(filePath)

	if err != nil {
		return -1, err
	}

	solution := algorithmLogic(reads)

	if solution == -1 {
		return -1, errors.New("no solution found")
	}

	return solution, nil
}

func algorithmLogic(lines []string) int {
	change := true
	totRemovableRollCount := 0
	for change == true {
		change = false
		removableRollCount := 0
		row := 0
		updatedLines := lines

		for row < len(lines) {
			col := 0

			for col < len(lines[0]) {
				neighborcount := 0
				if lines[row][col] == '@' {
					neighborcount += evaluate(lines[row], col)
					if row > 0 {
						neighborcount += evaluate(lines[row-1], col)
					}
					if row < len(lines)-1 {
						neighborcount += evaluate(lines[row+1], col)
					}
					if neighborcount < 5 {
						removableRollCount++
						change = true
						updatedLines[row] = lines[row][:col] + "." + lines[row][col+1:]
					}
				}

				col++
			}
			row++
			lines = updatedLines
		}
		totRemovableRollCount += removableRollCount
	}

	return totRemovableRollCount
}

func evaluate(line string, col int) int {
	neighbors := 0
	if col > 0 {
		if line[col-1] == '@' {
			neighbors++
		}
	}
	if col < len(line)-1 {
		if line[col+1] == '@' {
			neighbors++
		}
	}
	if line[col] == '@' {
		neighbors++
	}

	return neighbors
}
