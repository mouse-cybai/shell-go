package piscine

package piscine

func IsAlpha(s string) bool {
	runes := []rune(s)

	// If the string is empty, the loop won't run and it returns true
	for _, r := range runes {
		// Check if the character is NOT a lowercase letter 
		// AND NOT an uppercase letter
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			return false
		}
	}

	return true
}
