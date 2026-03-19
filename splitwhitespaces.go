package piscine

func SplitWhiteSpaces(s string) []string {
	var results []string
	var word []rune
	runes := []rune(s)

	for i := 0; i < len(runes); i++ {
		r := runes[i]
		// check current char not a white space
		if r != ' ' && r != '\t' && r != '\n' {
			word = append(word, r)
		} else {
			// white space and has char
			if len(word) > 0 {
				results = append(results, string(word))
				word = nil
			}
		}
	}
	if len(word) > 0 {
		results = append(results, string(word))
	}
	return results
}

/*Write a function that separates the words of a string and puts them in a string slice.

The separators are spaces, tabs and newlines.

*/
