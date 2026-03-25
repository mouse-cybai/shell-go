package piscine

func FirstRune(s string) rune {
	// 1. Convert the string to a slice of runes
	// This handles multi-byte characters correctly
	runes := []rune(s)

	// 2. Return the very first element at index 0
	return runes[0]
}
