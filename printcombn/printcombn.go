package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	// Start the recursion with an empty array of digits
	solveCombn(n, 0, []int{})
	z01.PrintRune('\n')
}

func solveCombn(n, start int, current []int) {
	// Base case: we have picked n digits
	if len(current) == n {
		// Print the combination
		for i, digit := range current {
			z01.PrintRune(rune(digit + '0'))
			if i == n-1 {
				// If it's the very last possible combination (e.g., 89 for n=2)
				// don't print the comma. This is the tricky part.
				if !isLast(n, current) {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
		return
	}

	for i := start; i <= 9; i++ {
		solveCombn(n, i+1, append(current, i))
	}
}

func isLast(n int, current []int) bool {
	for i := 0; i < n; i++ {
		if current[i] != 9-n+1+i {
			return false
		}
	}
	return true
}
