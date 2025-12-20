package day5

import (
	"adventutils"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Solve(fileName string) (int, error) {
	fmt.Println("Solving Day 5 Problem")
	filePath := fmt.Sprintf("../day5/%s.txt", fileName)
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
	freshcount := 0
	_, _, ranges, items := sortArray(lines)

	for _, item := range items {
		for _, ranger := range ranges {
			val := strings.Split(ranger, "-")
			l, _ := strconv.Atoi(val[0])
			h, _ := strconv.Atoi(val[1])

			if item >= l && item <= h {
				freshcount++
				break
			}
		}
	}

	return freshcount
}

func sortArray(lines []string) (int, int, []string, []int) {
	ranges := []string{}
	items := []int{}

	j := 0
	for i := 0; i < len(lines); i++ {
		if lines[i] == "" {
			break
		}
		ranges = append(ranges, lines[i])
		j++
	}

	min, _ := strconv.Atoi(lines[j+1])
	max := 0
	for i := j + 1; i < len(lines); i++ {
		val, _ := strconv.Atoi(lines[i])

		if val < min {
			min = val
		}
		if val > max {
			max = val
		}

		items = append(items, val)
	}

	return min, max, ranges, items

}

func algorithmLogic2(lines []string) int {
	_, _, ranges, _ := sortArray(lines)
	rangeMap := createMap(ranges)
	rangeMap = removeOverlaps(rangeMap)

	return countRangeMap(rangeMap)

}

func createMap(ranges []string) map[int]int {
	rangemap := make(map[int]int)
	for _, ranger := range ranges {
		val := strings.Split(ranger, "-")
		l, _ := strconv.Atoi(val[0])
		h, _ := strconv.Atoi(val[1])
		rangemap[l] = max(rangemap[l], h)
	}

	return rangemap
}

func removeOverlaps(rangeMap map[int]int) map[int]int {
	combinedRangeMap := make(map[int]int)

	keys := []int{}
	for key := range rangeMap {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	for _, k := range keys {
		l := k
		h := rangeMap[l]
		updated := false
		for L, H := range combinedRangeMap {
			if L <= l && l <= H {
				H = max(h, H)
				combinedRangeMap[L] = H
				updated = true
			}
			if L <= h && h <= H {
				delete(combinedRangeMap, L)
				L = min(l, L)
				combinedRangeMap[L] = H
				updated = true
			}
		}
		if !updated {
			combinedRangeMap[l] = h
		}
	}

	return combinedRangeMap
}

func countRangeMap(rangeMap map[int]int) int {
	count := 0
	for low, high := range rangeMap {
		count += high - low + 1
	}
	return count
}
