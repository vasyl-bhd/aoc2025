package utils

import (
	"fmt"
	"strconv"
)

func StrToInt(str string) int {
	s, err := strconv.Atoi(str)

	if err != nil {
		fmt.Println("Error reading file " + err.Error())

	}

	return s
}
