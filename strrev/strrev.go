package piscine

func StrRev(s string) string {
	runes := []rune(s)
	n := 0
	// Get the length manually (since we practiced StrLen!)
	for range runes {
		n++
	}

	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		// The Go "One-Line Swap" we talked about earlier:
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}
