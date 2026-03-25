package piscine

func BasicAtoi(s string) int {
	res := 0
	for _, char := range s {
		// Convert rune to its integer digit value
		digit := int(char - '0')
		// Move the current result to the left and add the new digit
		res = (res * 10) + digit
	}
	return res
}
