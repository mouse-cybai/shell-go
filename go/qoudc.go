package piscine

import "github.com/01-edu/z01"

func QuadC(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			// 1. Handle TOP row
			if row == 1 {
				if col == 1 || col == x {
					z01.PrintRune('A')
				} else {
					z01.PrintRune('B')
				}
				// 2. Handle BOTTOM row
			} else if row == y {
				if col == 1 || col == x {
					z01.PrintRune('C')
				} else {
					z01.PrintRune('B')
				}
				// 3. Handle MIDDLE rows
			} else {
				if col == 1 || col == x {
					z01.PrintRune('B')
				} else {
					z01.PrintRune(' ')
				}
			}
		}
		z01.PrintRune('\n')
	}
}
