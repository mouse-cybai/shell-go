package piscine

func ToUpper(s string) string {
	runes := []rune(s)

	for i := 0; i < len(runes); i++ {
		// 1. Check if the character is lowercase ('a' is 97, 'z' is 122)
		if runes[i] >= 'a' && runes[i] <= 'z' {
			// 2. Subtract 32 to get the Uppercase version ('A' is 65)
			runes[i] = runes[i] - 32
		}
	}

	// 3. Convert the slice of runes back into a string
	return string(runes)
}
