package main

import (
	"aoc2025/utils"
	"bufio"
	"fmt"
	"os"
	"strings"
)

const Roll = "@"
const Empty = "."
const CanAccess = "x"

func main() {
	input := readFile()

	task1(input)
	task2(input)
}

func task1(input [][]string) {
	rollCount := 0

	newStage := getNewStage(input)

	for y := 0; y < len(newStage); y++ {
		for x := 0; x < len(newStage[y]); x++ {
			if newStage[y][x] == CanAccess {
				rollCount++
			}
		}
	}

	fmt.Printf("Rolls count: %d\n", rollCount)
}

func task2(input [][]string) {
	rollCount := 0
	iterationsCount := 1
	generationsEqual := true

	for generationsEqual {
		fmt.Printf("Running %d iteration\n", iterationsCount)
		newStage := getNewStage(input)

		utils.PrintMatrix(newStage)
		for y := 0; y < len(newStage); y++ {
			for x := 0; x < len(newStage[y]); x++ {
				if newStage[y][x] == CanAccess {
					rollCount++
					newStage[y][x] = Empty
				}
			}
		}

		generationsEqual = !utils.IsMatrixEqual(newStage, input)
		iterationsCount++
		input = newStage
	}

	fmt.Printf("Rolls count: %d\n", rollCount)
}

func isCellValid(input [][]string, cellRow int, cellCol int) bool {
	neighbourCellsCount := 0
	for row := cellRow - 1; row <= cellRow+1; row++ {
		for col := cellCol - 1; col <= cellCol+1; col++ {

			isOutOfBounds := row < 0 || col < 0 || row > len(input)-1 || col > len(input[row])-1
			isInputCell := cellRow == row && cellCol == col

			if isOutOfBounds || isInputCell {
				continue
			}

			isEmptyRoll := input[row][col] == Empty

			if isEmptyRoll {
				continue
			}

			if input[row][col] == Roll {
				neighbourCellsCount++
			}

			if neighbourCellsCount >= 4 {
				return false
			}
		}
	}

	return true
}

func getNewStage(input [][]string) [][]string {
	result := make([][]string, len(input))
	for i := range input {
		result[i] = make([]string, len(input[i]))
		copy(result[i], input[i])
	}

	for row := 0; row < len(input); row++ {
		for col := 0; col < len(input[row]); col++ {
			isEmptyRoll := input[row][col] == Empty
			if isEmptyRoll {
				continue
			}

			if isCellValid(input, row, col) {
				result[row][col] = CanAccess
			}

		}
	}
	return result
}

func readFile() (result [][]string) {
	f, err := os.Open("day4/input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")

		result = append(result, line)
	}

	return result
}
