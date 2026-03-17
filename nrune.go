package piscine

func NRune(s string, n int) rune {
	runes := []rune(s)
	length := 0
	for range runes {
		length++
	}
	// Check if n is out of bounds
	if n <= 0 || n > length {
		return 0
	}
	// Return the rune at position n-1
	return runes[n-1]
}
