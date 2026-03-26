package piscine

func LoafOfBread(str string) string {
	// 1. Remove all spaces to get the 'bread' content
	var clean []rune
	for _, r := range str {
		if r != ' ' {
			clean = append(clean, r)
		}
	}

	// 2. Initial length check
	if len(clean) < 5 {
		return "Invalid Output\n"
	}

	// 3. Process the cleaned slice: Take 5, Skip 1
	var result string
	for i := 0; i < len(clean); i += 6 {
		// Take up to 5 characters
		for j := 0; j < 5; j++ {
			if i+j < len(clean) {
				result += string(clean[i+j])
			}
		}
		// Add space if there's more 'bread' after the current chunk + skipped char
		if i+6 < len(clean) {
			result += " "
		}
	}

	// 4. Final formatting
	// Trim any trailing space that might have been added
	for len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}
