package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arg := os.Args[0]
	name := []rune(arg)
	lastSlash := -1
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '/' || name[i] == '\\' {
			lastSlash = i
			break
		}
	}
	for i := lastSlash + 1; i < len(name); i++ {
		z01.PrintRune(name[i])
	}
	z01.PrintRune('\n')
}
