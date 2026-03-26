package piscine

func LoafOfBread(str string) string {
	// 1. Filter out all spaces to get the "bread" content
	var clean []rune
	for _, r := range str {
		if r != ' ' {
			clean = append(clean, r)
		}
	}

	// 2. Return invalid if too short
	if len(clean) < 5 {
		return "Invalid Output\n"
	}

	// 3. Process the cleaned bread: Take 5, Skip 1
	var result string
	for i := 0; i < len(clean); i++ {
		// Every 6th character (index 5, 11, 17...) is the "skip" character
		if (i+1)%6 == 0 {
			continue
		}

		result += string(clean[i])

		// After every 5 characters added, add a space 
		// if there's enough bread left for another chunk after the skip
		// Current length in result without spaces % 5 == 0 check
		contentCount := 0
		for _, r := range result {
			if r != ' ' {
				contentCount++
			}
		}

		if contentCount%5 == 0 && i+2 < len(clean) {
			result += " "
		}
	}

	// 4. Remove any accidental trailing space and add newline
	for len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}
