package piscine

func LoafOfBread(str string) string {
	// First, remove all spaces from the original string
	cleanStr := ""
	for _, char := range str {
		if char != ' ' {
			cleanStr += string(char)
		}
	}

	// Check if the cleaned string is too short
	if len(cleanStr) < 5 {
		return "Invalid Output\n"
	}

	res := ""
	count := 0
	for i := 0; i < len(cleanStr); i++ {
		// Every 6th character is "skipped" (ignored)
		if (i+1)%6 == 0 {
			continue
		}
		res += string(cleanStr[i])
		count++
		
		// Add a space after every 5 characters collected, 
		// but not if we are at the very end of the string
		if count == 5 && i < len(cleanStr)-1 {
			// Only add space if there are actually more characters left to process
			// that aren't just the skipped ones
			remainingChars := false
			for j := i + 1; j < len(cleanStr); j++ {
				if (j+1)%6 != 0 {
					remainingChars = true
					break
				}
			}
			if remainingChars {
				res += " "
				count = 0
			}
		}
	}
	
	// Trim any trailing space before adding the newline
	for len(res) > 0 && res[len(res)-1] == ' ' {
		res = res[:len(res)-1]
	}

	return res + "\n"
}
