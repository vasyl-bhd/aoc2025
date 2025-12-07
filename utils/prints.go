package utils

import "fmt"

func PrintMatrix[T any](input [][]T) {
	for y := 0; y < len(input); y++ {
		for x := 0; x < len(input[y]); x++ {
			fmt.Printf("%v ", input[y][x])
		}
		fmt.Println()
	}
}
