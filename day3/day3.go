package day3

import (
	"adventutils"
	"errors"
	"fmt"
	"math"
	"strconv"
)

func Solve(fileName string) (string, error) {
	fmt.Println("Solving Day 3 Problem")
	filePath := fmt.Sprintf("../day3/%s.txt", fileName)
	reads, err := adventutils.ReadFileLines(filePath)

	if err != nil {
		return "", err
	}

	solution := algorithmLogic2(reads)
	// for index, value := range reads {
	// 	fmt.Printf("Index: %d, Value: %s\n", index, value)
	// }

	if solution == "" {
		return "", errors.New("no solution found")
	}

	return solution, nil
}

func algorithmLogic(lines []string) string {
	totvolt := 0

	for _, r := range lines {
		maxvolt := maxvolt(r)
		totvolt += maxvolt
	}
	return strconv.Itoa(totvolt)
}

func maxvolt(line string) int {
	maxFirstDig := 0
	firstDigIndex := 0
	maxSecondDig := 0
	for i, r := range line[0 : len(line)-1] {
		if int(r-'0') > maxFirstDig {
			maxFirstDig = int(r - '0')
			firstDigIndex = i
		}
	}

	for _, r := range line[firstDigIndex+1:] {
		if int(r-'0') > maxSecondDig {
			maxSecondDig = int(r - '0')
		}
	}

	return 10*maxFirstDig + maxSecondDig
}

func algorithmLogic2(lines []string) string {
	totvolt := float64(0)

	for _, r := range lines {
		maxvolt := maxvolt2(r)
		totvolt += maxvolt
	}
	return strconv.FormatFloat(totvolt, 'f', -1, 64)
}

func maxvolt2(line string) float64 {
	var maxVal [12]int
	begin := 0
	end := -11
	for i := range maxVal {
		tempbegin := begin
		for j, val := range line[tempbegin : len(line)+end] {
			if maxVal[i] < int(val-'0') {
				maxVal[i] = int(val - '0')
				begin = tempbegin + j + 1
			}
		}
		end++
	}
	fmt.Printf("Val Array: %v\n", maxVal)
	return numerizeArray(maxVal)
}

func numerizeArray(arr [12]int) float64 {
	sum := float64(0)
	for i, val := range arr {
		sum += math.Pow10(11-i) * float64(val)
	}
	return sum
}
