package piscine

func DivMod(a int, b int, div *int, mode *int) {
	*div = a / b
	*mode = a % b

}
