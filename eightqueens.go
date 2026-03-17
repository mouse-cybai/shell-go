package piscine

import "github.com/01-edu/z01" // Standard 01-edu print function

func EightQueens() {
	// table stores the row position (1-8) for each of the 8 columns
	table := [8]int{}
	solve(&table, 0)
}

func solve(table *[8]int, col int) {
	// Base Case: If we placed queens in all 8 columns, print the result
	if col == 8 {
		for i := 0; i < 8; i++ {
			z01.PrintRune(rune(table[i] + '0'))
		}
		z01.PrintRune('\n')
		return
	}

	// Try placing a queen in rows 1 through 8 for the current column
	for row := 1; row <= 8; row++ {
		if isSafe(table, col, row) {
			table[col] = row    // Place queen
			solve(table, col+1) // Recurse to next column
			// Backtracking happens automatically when the loop continues
		}
	}
}

func isSafe(table *[8]int, col int, row int) bool {
	for i := 0; i < col; i++ {
		prevRow := table[i]
		// 1. Check if same row
		if prevRow == row {
			return false
		}
		// 2. Check diagonals
		// If the horizontal distance == vertical distance, they are on a diagonal
		diffCol := col - i
		diffRow := row - prevRow
		if diffRow < 0 {
			diffRow = -diffRow
		}
		if diffCol == diffRow {
			return false
		}
	}
	return true
}
