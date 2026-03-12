package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		z01.PrintRune('-')
		// Handle the smallest int manually if needed, 
		// or use recursion to avoid overflow
	}

	printRecursive(n)
}

func printRecursive(n int) {
	if n == 0 {
		return
	}

	// Calculate the digit
	digit := n % 10
	if digit < 0 {
		digit = -digit
	}

	// Recurse first to print higher digits
	printRecursive(n / 10)

	// Print current digit
	z01.PrintRune(rune(digit + '0'))
}
