package piscine

func IsNumeric(s string) bool {
	runes := []rune(s)

	for _, r := range runes {
		// If the character is NOT between '0' and '9', return false
		if r < '0' || r > '9' {
			return false
		}
	}

	// If the loop finishes (or string is empty), return true
	return true
}
