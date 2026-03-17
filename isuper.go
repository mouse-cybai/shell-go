package piscine

func IsUpper(s string) bool {
	// 1. Convert to a slice of runes for safety
	runes := []rune(s)

	for _, r := range runes {
		// 2. If the character is NOT between 'A' and 'Z', it's not all uppercase
		if r < 'A' || r > 'Z' {
			return false
		}
	}

	// 3. If we checked everything and found no lowercase/symbols, return true
	return true
}
