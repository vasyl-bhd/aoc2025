package utils

func IsMatrixEqual(a, b [][]string) bool {
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(a[i]); j++ {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}
	return true
}

func Transpose[T any](m [][]T) [][]T {
	if len(m) == 0 || len(m[0]) == 0 {
		return m
	}

	rows := len(m)
	cols := len(m[0])
	result := make([][]T, cols)

	for i := range result {
		result[i] = make([]T, rows)
	}

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			result[col][row] = m[row][col]
		}
	}

	return result
}
