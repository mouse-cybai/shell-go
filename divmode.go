package piscine

func DivMode(a int, b int, div *int, mode *int) {
	*div = a / b
	*mode = a % b

}
