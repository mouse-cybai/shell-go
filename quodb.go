package piscine

import "github.com/01-edu/z01"

func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			// 1. Handle TOP Corners
			if row == 1 {
				if col == 1 {
					z01.PrintRune('/')
				} else if col == x {
					z01.PrintRune('\\')
				} else {
					z01.PrintRune('*') // Top edge
				}
				// 2. Handle BOTTOM Corners
			} else if row == y {
				if col == 1 {
					z01.PrintRune('\\')
				} else if col == x {
					z01.PrintRune('/')
				} else {
					z01.PrintRune('*') // Bottom edge
				}
				// 3. Handle MIDDLE Rows
			} else {
				if col == 1 || col == x {
					z01.PrintRune('*') // Side edges
				} else {
					z01.PrintRune(' ') // Empty space
				}
			}
		}
		z01.PrintRune('\n')
	}
}
