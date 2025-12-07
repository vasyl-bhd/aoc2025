package main

import (
	"aoc2025/utils"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Sequence struct {
	name  string
	steps int
}

func (s *Sequence) getMultiplier() int {
	switch s.name {
	case "L":
		return -1
	case "R":
		return 1
	}

	return 1
}

func main() {
	sequence := readFile()
	utils.TimedExec("task1", func() {
		task1(sequence)
	})

	utils.TimedExec("task2", func() {
		task2(sequence)
	})
}

func rotate(step Sequence, currentPosition int) (int, int) {
	numberOfRotations := 0
	newPos := currentPosition
	for range step.steps {
		newPos += step.getMultiplier()

		if newPos > 99 {
			newPos = 0
		} else if newPos < 0 {
			newPos = 99
		}
		if newPos == 0 {
			numberOfRotations++
		}
	}

	return numberOfRotations, newPos
}

func task2(sequence []Sequence) {
	zerosCount := 0
	currentPosition := 50

	for _, step := range sequence {
		rotationNumber, newPosition := rotate(step, currentPosition)
		currentPosition = utils.Abs(newPosition)

		if rotationNumber > 0 {
			zerosCount += rotationNumber
		}
	}
	fmt.Println(zerosCount)
}

func task1(sequence []Sequence) {
	zerosCount := 0
	currentPosition := 50

	for _, step := range sequence {
		currentPosition = (currentPosition + (step.getMultiplier() * step.steps)) % 100

		if currentPosition == 0 {
			zerosCount++
		}
	}
	fmt.Println(zerosCount)
}

func readFile() (result []Sequence) {
	f, err := os.Open("day1/input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()
		n, _ := strconv.Atoi(strings.TrimLeft(line, "LR"))

		result = append(result, Sequence{
			name:  strings.TrimRight(line, "0123456789"),
			steps: n,
		})
	}

	return result
}
