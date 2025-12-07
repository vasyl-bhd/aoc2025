package utils

func Abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

func DivMod(a, b int) (int, int) {
	return a / b, a % b
}
