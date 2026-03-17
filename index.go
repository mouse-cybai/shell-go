package piscine

func Index(s string, toFind string) int {
	// 1. Get the lengths of both strings
	lenS := len(s)
	lenF := len(toFind)

	// 2. Handle empty 'toFind' (Standard Go behavior returns 0)
	if lenF == 0 {
		return 0
	}

	// 3. Loop through the main string 's'
	// We only need to go up to (lenS - lenF) because
	// there's no room for 'toFind' after that point.
	for i := 0; i <= lenS-lenF; i++ {
		// 4. Compare a "slice" of 's' starting at 'i' with 'toFind'
		if s[i:i+lenF] == toFind {
			return i // Found the match!
		}
	}

	// 5. If the loop finishes with no match
	return -1
}
