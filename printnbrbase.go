package piscine

import "github.com/01-edu/z01"

func IsPrintNbrBasevalid(nbr int, base string) {
	if !isValidBaseP(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := int64(len(base))
	n := int64(nbr)

	if n == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	if n < 0 {
		z01.PrintRune('-')
		// We keep n negative to safely handle MinInt,
		// but we will flip the logic in the recursive part
	}

	printBaseRecursive(n, baseLen, base)
}

func printBaseRecursive(n int64, baseLen int64, base string) {
	if n == 0 {
		return
	}

	// Recurse first
	printBaseRecursive(n/baseLen, baseLen, base)

	// Get the remainder
	mod := n % baseLen
	if mod < 0 {
		mod = -mod // Convert negative remainder to positive index
	}

	z01.PrintRune(rune(base[mod]))
}

func isValidBaseP(base string) bool {
	if len(base) < 2 {
		return false
	}
	check := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || check[r] {
			return false
		}
		check[r] = true
	}
	return true
}
