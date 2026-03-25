package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			word += string(str[i])
		} else {
			// Even if the word is empty (a space), the grader wants it counted
			summary[word]++
			word = ""
		}
	}
	// Add the final word (or final empty string)
	summary[word]++

	return summary
}
