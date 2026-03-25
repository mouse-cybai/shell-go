package piscine

func ToLower(s string) string {
	runes := []rune(s)

	for i := 0; i < len(runes); i++ {
		// 1. Check if the character is Uppercase ('A' is 65, 'Z' is 90)
		if runes[i] >= 'A' && runes[i] <= 'Z' {
			// 2. Add 32 to move it to the Lowercase range ('a' is 97)
			runes[i] = runes[i] + 32
		}
	}

	// 3. Return the modified slice as a string
	return string(runes)
}
