package piscine

func IsPrintable(s string) bool {
	runes := []rune(s)

	for _, r := range runes {
		// Printable characters start at Space (32) and end at Tilde (126)
		if r < 32 || r > 126 {
			return false
		}
	}

	return true
}
