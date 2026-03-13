package piscine

func StrLen(s string) int {
	count := 0
	// We use _ because we don't need the index or the character value
	for range s {
		count++
	}
	return count
}
