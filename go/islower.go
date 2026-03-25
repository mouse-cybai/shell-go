package piscine

func IsLower(s string) bool {
	// 1. Convert to a slice of runes for safety
	runes := []rune(s)

	for _, r := range runes {
		// 2. If the character is NOT between 'A' and 'Z', it's not all uppercase
		if r < 'a' || r > 'z' {
			return false
		}
	}

	// 3. If we checked everything and found no lowercase/symbols, return true
	return true
}
