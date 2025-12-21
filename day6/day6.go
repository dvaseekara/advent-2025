package day6

import (
	"adventutils"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Solve(fileName string) (int, error) {
	fmt.Println("Solving Day 6 Problem")
	filePath := fmt.Sprintf("../day6/%s.txt", fileName)
	reads, err := adventutils.ReadFileLines(filePath)

	if err != nil {
		return -1, err
	}

	solution := algorithmLogic2(reads)

	if solution == -1 {
		return -1, errors.New("no solution found")
	}

	return solution, nil
}

func algorithmLogic(lines []string) int {
	intSlices, opSlice := processInput(lines)
	sum := 0

	for i, op := range opSlice {
		if op == "+" {
			sum += intSlices[0][i] + intSlices[1][i] + intSlices[2][i] + intSlices[3][i]
		} else if op == "*" {
			sum += intSlices[0][i] * intSlices[1][i] * intSlices[2][i] * intSlices[3][i]
		}
	}
	return sum
}

func processInput(lines []string) ([][]int, []string) {
	intSlices := [][]int{}
	opSlice := []string{}
	for i, line := range lines {
		if i != 4 {
			strSlice := strings.Split(line, " ")
			intSlice := []int{}
			for _, str := range strSlice {
				i, _ := strconv.Atoi(str)
				if i != 0 {
					intSlice = append(intSlice, i)
				}
			}
			intSlices = append(intSlices, intSlice)
		} else {
			for _, runer := range line {
				str := string(runer)
				if str != " " {
					opSlice = append(opSlice, str)
				}
			}
		}
	}
	return intSlices, opSlice
}

func algorithmLogic2(lines []string) int {
	sum := 0
	for i := 0; i < len(lines[4]); i++ {
		val := 0
		op := ""
		if lines[4][i] != ' ' {
			op = string(lines[4][i])
			val = findNum(string(lines[0][i]), string(lines[1][i]), string(lines[2][i]), string(lines[3][i]), op)
			i++
		}

		for i < len(lines[4]) && lines[4][i] == ' ' {
			if op == "+" {
				val += findNum(string(lines[0][i]), string(lines[1][i]), string(lines[2][i]), string(lines[3][i]), op)
			} else if op == "*" {
				val = val * findNum(string(lines[0][i]), string(lines[1][i]), string(lines[2][i]), string(lines[3][i]), op)
			}
			i++
		}
		sum += val
		i--
	}
	return sum
}

func findNum(a, b, c, d, op string) int {
	A, _ := strconv.Atoi(a)
	B, _ := strconv.Atoi(b)
	C, _ := strconv.Atoi(c)
	D, _ := strconv.Atoi(d)

	val := 0
	if D != 0 {
		val = A*1000 + B*100 + C*10 + D
	} else if C != 0 {
		val = A*100 + B*10 + C
	} else if B != 0 {
		val = A*10 + B
	} else {
		val = A
	}

	if val == 0 {
		if op == "+" {
			return 0
		} else if op == "*" {
			return 1
		}
		return 0
	}
	return val
}
