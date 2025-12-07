package main

import (
	"aoc2025/utils"
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

const Add = "+"
const Multiply = "*"

func main() {
	//input, ops := readFileT1()
	//task1(input, ops)

	input2, ops2 := readFileT2()
	utils.PrintMatrix(input2)
	weirdMatrix := readMatrixCephalopodishly(input2)

	utils.PrintMatrix(weirdMatrix)
	slices.Reverse(ops2[:])
	task2(weirdMatrix, ops2)

}

func task1(inputs [][]int, ops []string) {
	transposedInput := utils.Transpose(inputs)

	totalSum := getTotalSum(transposedInput, ops)
	fmt.Printf("Result: %d\n", totalSum)
}

func getTotalSum(transposedInput [][]int, ops []string) int {
	totalSum := 0
	for row := 0; row < len(transposedInput); row++ {
		localSum := 0

		for col := 0; col < len(transposedInput[row]); col++ {
			if ops[row] == Add {
				localSum += transposedInput[row][col]
				continue
			}

			if ops[row] == Multiply {
				if localSum == 0 {
					localSum = 1
				}
				localSum *= transposedInput[row][col]
				continue
			}
		}
		fmt.Printf("local sum: %d\n", localSum)

		totalSum += localSum

	}
	return totalSum
}

func task2(inputs [][]int, ops []string) {
	totalSum := getTotalSum(inputs, ops)
	fmt.Printf("Result: %d\n", totalSum)
}

func readMatrixCephalopodishly(input [][]string) (result [][]int) {
	rows := len(input)
	cols := len(input[0])

	resultRow := make([]int, 0, 30)
	for col := cols - 1; col >= 0; col-- {
		str := ""
		for row := 0; row < rows; row++ {
			str += input[row][col]
		}

		trimmed := strings.Trim(str, " ")

		if len(trimmed) != 0 {
			resultRow = append(resultRow, utils.StrToInt(trimmed))
			if col == 0 {
				result = append(result, resultRow)
			}
		} else {
			result = append(result, resultRow)
			resultRow = make([]int, 0, 30)
		}
	}

	return result
}

func readFileT2() (inputs [][]string, ops []string) {
	f, err := os.Open("day6/input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()

		strs := strings.Split(line, "")
		inputs = append(inputs, strs)

	}

	for _, op := range inputs[len(inputs)-1:][0] {
		st := strings.Trim(op, " ")
		if len(st) > 0 {
			ops = append(ops, st)

		}
	}
	return inputs[:len(inputs)-1], ops
}

func readFileT1() (inputs [][]int, ops []string) {
	f, err := os.Open("day6/input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()

		strs := strings.Split(line, " ")

		numsRow := make([]int, 0)

		for _, str := range strs {
			if len(str) == 0 {
				continue
			}
			if str == Add || str == Multiply {
				ops = append(ops, str)
				continue
			}
			num := utils.StrToInt(strings.Trim(str, " "))
			numsRow = append(numsRow, num)
		}
		if len(numsRow) > 0 {
			inputs = append(inputs, numsRow)
		}

	}

	return inputs, ops
}
