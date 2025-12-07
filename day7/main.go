package main

import (
	"aoc2025/utils"
	"bufio"
	"fmt"
	"os"
	"strings"
)

const Location = "S"
const EmptySpace = "."
const Splitter = "^"

func main() {
	input := readFile()

	utils.PrintMatrix(input)

	task1(input)
	task2(input)
}

func getOrDefault(m map[int]int, key int, defValue int) int {
	_, ok := m[key]
	if !ok {
		return defValue
	} else {
		return m[key]
	}
}

func task1(input [][]string) {
	startCol := (len(input[0]) - 1) / 2

	beams := make(map[int]int)
	beams[startCol] = 1

	sum := 0
	for row := 1; row < len(input); row++ {

		for beamColumn, beamCount := range beams {
			if input[row][beamColumn] == EmptySpace {
				continue
			}
			sum += 1

			beams[beamColumn-1] = getOrDefault(beams, beamColumn, 0) + beamCount
			beams[beamColumn+1] = getOrDefault(beams, beamColumn, 0) + beamCount

			delete(beams, beamColumn)
		}
	}
	fmt.Println(sum)
}

func task2(input [][]string) {
	startCol := (len(input[0]) - 1) / 2

	beams := make(map[int]int)
	beams[startCol] = 1

	sumOfAllVariations := 0
	for row := 1; row < len(input); row++ {

		for beamColumn, beamCount := range beams {
			if input[row][beamColumn] == EmptySpace {
				continue
			}

			beams[beamColumn-1] = getOrDefault(beams, beamColumn-1, 0) + beamCount
			beams[beamColumn+1] = getOrDefault(beams, beamColumn+1, 0) + beamCount

			delete(beams, beamColumn)
		}
	}

	for _, vals := range beams {
		sumOfAllVariations += vals
	}

	fmt.Println(sumOfAllVariations)
}
func readFile() (input [][]string) {
	f, err := os.Open("day7/input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()

		strs := strings.Split(line, "")

		if len(line) == 0 {
			continue
		}

		input = append(input, strs)

	}

	return input
}
