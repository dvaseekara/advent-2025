package day2

import (
	"adventutils"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Solve(fileName string) (string, error) {
	fmt.Println("Solving Day 2 Problem")
	filePath := fmt.Sprintf("../day2/%s.txt", fileName)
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
	count := 0
	ranges := strings.Split(lines[0], ",")

	for _, r := range ranges {
		bounds := strings.Split(r, "-")
		boundlow, _ := strconv.Atoi(bounds[0])
		boundhigh, _ := strconv.Atoi(bounds[1])

		for i := boundlow; i <= boundhigh; i++ {
			if doubleval(strconv.Itoa(i)) {
				count += i
			}
		}
	}
	return strconv.Itoa(count)
}

func algorithmLogic2(lines []string) string {
	count := 0
	ranges := strings.Split(lines[0], ",")

	for _, r := range ranges {
		bounds := strings.Split(r, "-")
		boundlow, _ := strconv.Atoi(bounds[0])
		boundhigh, _ := strconv.Atoi(bounds[1])

		for i := boundlow; i <= boundhigh; i++ {
			if multival(strconv.Itoa(i)) {
				count += i
			}
		}
	}
	return strconv.Itoa(count)
}

func multival(s string) bool {
	for i := 2; i <= len(s); i++ {
		ismultival := true
		if len(s)%i == 0 {
			partlen := len(s) / i
			firstPart := s[0:partlen]
			for j := 1; j < i; j++ {
				if s[j*partlen:(j+1)*partlen] != firstPart {
					ismultival = false
					break
				}
			}
			if ismultival {
				println("Multi Value: ", s)
				return true
			}
		}
	}
	return false
}

func doubleval(val string) bool {
	if val[0:len(val)/2] == val[len(val)/2:] {
		println("Double Value: ", val)
		return true
	}
	return false
}
