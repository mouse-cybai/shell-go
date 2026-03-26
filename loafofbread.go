package piscine

func LoafOfBread(str string) string {
	temp := ""
	for _, char := range str {
		if char != ' ' {
			temp += string(char)
		}
	}

	if len(temp) < 5 {
		return "Invalid Output\n"
	}

	final := ""
	count := 0
	for i := 0; i < len(temp); i++ {
		if count < 5 {
			final += string(temp[i])
			count++
		}
		
		// If we just hit 5 characters, we MUST skip the next one
		if count == 5 {
			i++ // This is the "Skip"
			count = 0
			// Add a space only if there is at least one more valid char after the skip
			if i+1 < len(temp) {
				final += " "
			}
		}
	}

	// Trim trailing space
	for len(final) > 0 && final[len(final)-1] == ' ' {
		final = final[:len(final)-1]
	}

	return final + "\n"
}
