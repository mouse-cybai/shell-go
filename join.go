package piscine

func Join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}

	// 1. Initialize the result with the first string
	res := strs[0]

	// 2. Loop through the REST of the strings (starting at index 1)
	for i := 1; i < len(strs); i++ {
		// 3. Add the separator, then the next string
		res += sep + strs[i]
	}

	return res
}
