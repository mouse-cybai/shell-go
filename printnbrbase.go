package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// 1. Validate the base
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)

	// 2. Handle negative numbers using int64 for safety
	n := int64(nbr)
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	// 3. Handle 0
	if n == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// 4. Use the unique name here
	printBaseRecursive(n, int64(baseLen), base)
}

// Renamed this to avoid conflict with printnbr.go
func printBaseRecursive(n int64, baseLen int64, base string) {
	if n == 0 {
		return
	}
	printBaseRecursive(n/baseLen, baseLen, base)
	z01.PrintRune(rune(base[n%baseLen]))
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	// Rules: no +, no -, no duplicates
	check := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || check[r] {
			return false
		}
		check[r] = true
	}
	return true
}
