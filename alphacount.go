package piscine

func AlphaCount(s string) int {
	count := 0
	// 1. Convert to []rune to handle potential special characters in the string
	runes := []rune(s)

	for _, r := range runes {
		// 2. Check if the rune is between 'a' and 'z' OR 'A' and 'Z'
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			count++
		}
	}

	return count
}
