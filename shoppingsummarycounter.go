package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			word += string(str[i])
		} else {
			// If we hit a space and 'word' isn't empty, it's a valid item
			if word != "" {
				summary[word]++
				word = ""
			}
		}
	}
	// Important: Handle the very last word after the loop ends
	if word != "" {
		summary[word]++
	}

	return summary
}
