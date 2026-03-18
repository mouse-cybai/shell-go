package piscine

func TrimAtoi(s string) int {
	res := 0
	sign := 1
	foundDigit := false

	for _, r := range s {
		// 1. Check for the negative sign ONLY if we haven't found a digit yet
		if r == '-' && !foundDigit {
			sign = -1
		}

		// 2. If it's a digit, add it to the result
		if r >= '0' && r <= '9' {
			foundDigit = true
			res = res*10 + int(r-'0')
		}
	}

	return res * sign
}
