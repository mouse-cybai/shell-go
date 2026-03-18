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

	// 2. Handle 0 separately
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// 3. Handle negative numbers
	// We use a long to avoid overflow issues with MinInt
	n := int64(nbr)
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	// 4. Recursive conversion
	printRecursive(n, int64(baseLen), base)
}

func printRecursive(n int64, baseLen int64, base string) {
	if n == 0 {
		return
	}
	printRecursive(n/baseLen, baseLen, base)
	z01.PrintRune(rune(base[n%baseLen]))
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	check := make(map[rune]bool)
	for _, r := range base {
		// Rule: No + or -
		if r == '+' || r == '-' {
			return false
		}
		// Rule: Characters must be unique
		if check[r] {
			return false
		}
		check[r] = true
	}
	return true
}
