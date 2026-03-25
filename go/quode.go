package piscine

import "github.com/01-edu/z01"

func QuadE(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			// 1. Check Top-Left and Bottom-Right (A)
			if (row == 1 && col == 1) || (row == y && col == x && row > 1 && col > 1) {
				z01.PrintRune('A')
				// 2. Check Top-Right and Bottom-Left (C)
			} else if (row == 1 && col == x) || (row == y && col == 1) {
				z01.PrintRune('C')
				// 3. Edges (B)
			} else if row == 1 || row == y || col == 1 || col == x {
				z01.PrintRune('B')
				// 4. Middle Space
			} else {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}
