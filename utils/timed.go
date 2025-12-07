package utils

import (
	"fmt"
	"time"
)

func TimedExec(desc string, fn func()) {
	start := time.Now()
	fn()
	elapsed := time.Since(start)
	fmt.Printf("%s, elapsed %dµs:\n", desc, elapsed.Microseconds())
}
