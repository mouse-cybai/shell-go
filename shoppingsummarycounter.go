package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			word += string(str[i])
		} else {
			// Only add to map if the word is NOT empty
			if word != "" {
				summary[word]++
				word = ""
			}
		}
	}
	// Add the last word if the string doesn't end with a space
	if word != "" {
		summary[word]++
	}

	return summary
}
