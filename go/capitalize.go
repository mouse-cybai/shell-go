package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	isNewWord := true

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		// 1. Check if the current character is Alphanumeric
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if isNewWord {
				// Capitalize the first letter of the word
				if r >= 'a' && r <= 'z' {
					runes[i] = r - 32
				}
				isNewWord = false
			} else {
				// Lowercase the rest of the letters in the word
				if r >= 'A' && r <= 'Z' {
					runes[i] = r + 32
				}
			}
		} else {
			// If it's a symbol or space, the next alphanumeric is a new word
			isNewWord = true
		}
	}

	return string(runes)
}
