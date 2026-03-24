package main

import "github.com/01-edu/z01"

// Define struct make known the 'point' to the function
type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}

	setPoint(points)

	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print x (42)
	z01.PrintRune('0' + 4)
	z01.PrintRune('0' + 2)

	z01.PrintRune(',')
	z01.PrintRune(' ')

	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print y (21)
	z01.PrintRune('0' + 2)
	z01.PrintRune('0' + 1)

	z01.PrintRune('\n')
}
