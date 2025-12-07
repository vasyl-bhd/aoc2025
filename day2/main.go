package main

import (
	"aoc2025/structs"
	"aoc2025/utils"
	"fmt"
	"iter"
	"os"
	"strconv"
	"strings"
)

type StringRange struct {
	structs.Range[string]
}

func NewStringRange(from, to string) StringRange {
	return StringRange{
		Range: structs.Range[string]{From: from, To: to},
	}
}

func (rng *StringRange) ArrRange() iter.Seq2[string, int] {
	from := utils.StrToInt(rng.From)
	to := utils.StrToInt(rng.To)

	return func(yield func(string, int) bool) {
		for i := from; i <= to; i++ {
			if !yield(strconv.Itoa(i), i) {
				return
			}
		}
	}
}

func main() {
	input := readFile()
	utils.TimedExec("Task 1", func() {
		task1(input)
	})
	utils.TimedExec("Task 2", func() {
		task2(input)
	})
}

func task2(input []StringRange) {
	sum := 0
	for _, rng := range input {
		for str, num := range rng.ArrRange() {
			strLen := len(str)

			for i := 1; i < strLen/2+1; i++ {
				if strLen%i == 0 {
					chunk := str[:i]
					if strings.Repeat(chunk, strLen/i) == str {
						//fmt.Printf("ArrRange: %v, Invalid ID: %s\n", rng, str)
						sum += num
						break
					}
				}
			}

		}
	}

	fmt.Println(sum)
}

func task1(input []StringRange) {
	sum := 0
	for _, rng := range input {
		if (len(rng.From)^1) == 1 || (len(rng.To)^1) == 1 {
			continue
		}

		for str, intVal := range rng.ArrRange() {
			secondHalf := str[:len(str)/2]

			if secondHalf+secondHalf == str {
				sum += intVal
			}
		}
	}

	fmt.Println(sum)
}

func readFile() (result []StringRange) {
	fileBytes, _ := os.ReadFile("day2/input.txt")

	s := strings.Split(string(fileBytes), ",")

	for _, v := range s {
		rng := strings.Split(v, "-")
		result = append(result, NewStringRange(rng[0], rng[1]))
	}

	return result
}
