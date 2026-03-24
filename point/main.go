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

func putInt(n int) {
	if n > 9 {
		putInt(n / 10)
	}
	z01.PrintRune(rune(n%10 + '0'))
}

func main() {
	points := &point{}

	setPoint(points)

	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	putInt(points.x)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	putInt(points.y)
	z01.PrintRune('\n')
}
