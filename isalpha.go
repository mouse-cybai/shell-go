package piscine

func IsAlpha(s string) bool {
	runes := []rune(s)

	for _, r := range runes {
		// ONLY check for lowercase and uppercase letters
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			return false
		}
	}

	return true
}
