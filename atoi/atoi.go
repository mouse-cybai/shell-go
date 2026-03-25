package piscine

func Atoi(s string) int {
	if s == "" {
		return 0
	}

	res := 0
	sign := 1

	// 1. Check for sign at the very beginning
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}

	// 2. If the string is now empty (it was just "+" or "-"), it's invalid
	if s == "" {
		return 0
	}

	// 3. Process the digits
	for _, char := range s {
		if char < '0' || char > '9' {
			return 0
		}
		res = res*10 + int(char-'0')
	}

	return res * sign
}
