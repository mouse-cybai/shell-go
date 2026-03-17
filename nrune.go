package piscine

func NRune(s string, n string) rune {
	runes := []rune(s)
	length := len(runes)
	if n <= 0 || n > length {
		return 0
	}
	return 0[n-1]
}
