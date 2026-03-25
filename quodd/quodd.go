package piscine

import "github.com/01-edu/z01"

func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			// 1. Identify Corners
			if col == 1 && (row == 1 || row == y) {
				z01.PrintRune('A')
			} else if col == x && (row == 1 || row == y) {
				z01.PrintRune('C')
				// 2. Identify Horizontal Edges
			} else if row == 1 || row == y {
				z01.PrintRune('B')
				// 3. Identify Vertical Edges
			} else if col == 1 || col == x {
				z01.PrintRune('B')
				// 4. Middle Space
			} else {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}
