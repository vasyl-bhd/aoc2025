package main

import (
	"aoc2025/utils"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	input := readFile()
	utils.TimedExec("task1", func() {
		task1(input)
	})
	utils.TimedExec("task1", func() {
		task2(input)
	})

}

func task2(input []string) (sum int) {
	for _, seq := range input {
		numbersMayson := strings.Split(seq, "")
		bank := optimized(numbersMayson, 12)
		sum += utils.StrToInt(bank)
	}

	fmt.Println(sum)

	return sum
}

func task1(input []string) (sum int) {
	for _, seq := range input {
		numbersMayson := strings.Split(seq, "")
		bank := optimized(numbersMayson, 2)
		sum += utils.StrToInt(bank)
	}

	fmt.Println(sum)

	return sum
}

func optimized(bank []string, banksToUse int) (result string) {
	remainingBanks := banksToUse
	largestIdx := -1

	for i := 0; i < banksToUse; i++ {
		digitRange := bank[largestIdx+1 : len(bank)-remainingBanks+1]
		largestInRange, largest := largestDigitInRange(digitRange)
		largestIdx += largestInRange + 1
		remainingBanks--
		result += largest
	}

	return result
}

func largestDigitInRange(digitRange []string) (int, string) {
	index, largest := -1, "0"
	for ii, digit := range digitRange {
		if digit > largest {
			largest = digit
			index = ii
		}
	}

	return index, largest
}

func readFile() (result []string) {
	f, err := os.Open("day3/input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()

		result = append(result, line)
	}

	return result
}
