package main

import "github.com/01-edu/z01"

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

	// ASCII values for "x = 42, y = 21"
	// x=120, space=32, ==61, space=32, 4=52, 2=50, comma=44, space=32, y=121...
	ascii := []rune{120, 32, 61, 32, 52, 50, 44, 32, 121, 32, 61, 32, 50, 49, 10}

	for _, r := range ascii {
		z01.PrintRune(r)
	}
}
