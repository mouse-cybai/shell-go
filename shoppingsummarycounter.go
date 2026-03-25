package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	word := ""

	// Loop through string to separate words manually (avoiding imports)
	for i := 0; i <= len(str); i++ {
		if i < len(str) && str[i] != ' ' {
			word += string(str[i])
		} else {
			if word != "" {
				summary[word]++
				word = ""
			}
		}
	}

	return summary
}
