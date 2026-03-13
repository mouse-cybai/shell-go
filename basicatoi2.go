package piscine

func BasicAtoi2(s string) int {
	res := 0
	for _, char := range s {
		// If it's not between '0' and '9', it's invalid
		if char < '0' || char > '9' {
			return 0
		}
		// Convert and build the number
		digit := int(char - '0')
		res = (res * 10) + digit
	}
	return res
}
