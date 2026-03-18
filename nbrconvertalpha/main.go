package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	isUpper := false
	start := 0

	if args[0] == "--upper" {
		isUpper = true
		start = 1
	}

	for i := start; i < len(args); i++ {
		n := 0
		// Manual Atoi to convert string argument to number
		for _, r := range args[i] {
			if r < '0' || r > '9' {
				n = 99 // Set to out of range
				break
			}
			n = n*10 + int(r-'0')
		}

		if n < 1 || n > 26 {
			z01.PrintRune(' ')
		} else {
			if isUpper {
				z01.PrintRune(rune('A' + n - 1))
			} else {
				z01.PrintRune(rune('a' + n - 1))
			}
		}
	}
	z01.PrintRune('\n')
}
