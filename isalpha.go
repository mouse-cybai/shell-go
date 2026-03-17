package piscine

func IsAlphaNumeric(s string) bool {
	// 1. Convert to a slice of runes for safety
	runes := []rune(s)

	for _, r := range runes {
		// 2. Check if the character is NOT a lowercase letter
		// AND NOT an uppercase letter
		// AND NOT a number
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}

	// 3. If the loop completes (or string was empty), return true
	return true
}
