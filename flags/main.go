package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// Help message or no arguments
	if len(args) == 0 || contains(args, "--help") || contains(args, "-h") {
		printHelp()
		return
	}

	var strToInsert string
	var mainStr string
	orderFlag := false

	for _, arg := range args {
		if len(arg) >= 9 && arg[:9] == "--insert=" {
			strToInsert = arg[9:]
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			strToInsert = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			orderFlag = true
		} else {
			mainStr = arg
		}
	}

	result := mainStr + strToInsert

	if orderFlag {
		result = sortString(result)
	}

	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func contains(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func sortString(s string) string {
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		for j := i + 1; j < len(r); j++ {
			if r[i] > r[j] {
				r[i], r[j] = r[j], r[i]
			}
		}
	}
	return string(r)
}

func printHelp() {
	helpText := "--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument.\n"
	for _, r := range helpText {
		z01.PrintRune(r)
	}
}
