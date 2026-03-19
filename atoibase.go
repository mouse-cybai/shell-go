package piscine

func IsAtoiBaseValid(s string, base string) int {
	// 1. Validate the base using the same rules as PrintNbrBase
	if !isValidBaseA(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	// 2. Loop through the input string 's'
	for _, char := range s {
		// Find the index of the current character in the base string
		index := -1
		for i, b := range base {
			if char == b {
				index = i
				break
			}
		}

		// 3. If character is not in base, return 0 (as per instructions)
		if index == -1 {
			return 0
		}

		// 4. Calculate the value: (Current Result * Base Length) + Index
		result = result*baseLen + index
	}

	return result
}

func isValidBaseA(base string) bool {
	if len(base) < 2 {
		return false
	}

	// Rule: No + or - and unique characters
	check := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || check[r] {
			return false
		}
		check[r] = true
	}
	return true
}
