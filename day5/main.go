package main

import (
	"aoc2025/structs"
	"aoc2025/utils"
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	ranges, ids := readFile()

	utils.TimedExec("Task 1", func() {
		task1(ranges, ids)
	})
	utils.TimedExec("Task 2", func() {
		task2(ranges)
	})
}

func mergeRanges(rngs []structs.Range[int]) []structs.Range[int] {
	sortedRanges := slices.SortedFunc(slices.Values(rngs), func(o1 structs.Range[int], o2 structs.Range[int]) int {
		return o1.Compare(&o2)
	})

	merged := []structs.Range[int]{sortedRanges[0]}
	for i := 1; i < len(sortedRanges); i++ {
		current := sortedRanges[i]
		lastMerged := merged[len(merged)-1]

		if extended, overlaps := lastMerged.ExtendIfOverlaps(&current); overlaps {
			// Replace the last merged range with the extended one
			merged[len(merged)-1] = extended
		} else {
			// No overlap, add as a new range
			merged = append(merged, current)
		}
	}

	return merged
}

func isIngredientFresh(ranges []structs.Range[int], id int) bool {
	for _, rng := range ranges {
		if rng.Contains(id) {
			return true
		}
	}
	return false
}

func task1(ranges []structs.Range[int], ids []int) {

	freshCount := 0
	merged := mergeRanges(ranges)
	for _, id := range ids {
		if isIngredientFresh(merged, id) {
			freshCount++
		}
	}

	fmt.Println(freshCount)
}

func task2(ranges []structs.Range[int]) {
	merged := mergeRanges(ranges)

	totalLength := 0
	for _, rng := range merged {
		fmt.Printf("%v. Size: %d\n", rng, (rng.To+1)-(rng.From))
		totalLength += (rng.To + 1) - (rng.From)
	}

	fmt.Println(totalLength)
}

func readFile() (ranges []structs.Range[int], ids []int) {
	f, err := os.Open("day5/input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()

		if len(line) == 0 {
			continue
		}

		if strings.Contains(line, "-") {
			rng := strings.Split(line, "-")
			ranges = append(ranges, structs.Range[int]{
				From: utils.StrToInt(rng[0]),
				To:   utils.StrToInt(rng[1]),
			})
		} else {
			ids = append(ids, utils.StrToInt(line))
		}

	}

	return ranges, ids
}
