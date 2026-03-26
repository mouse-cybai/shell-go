package piscine

func LoafOfBread(str string) string {
	res := ""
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
		} else {
			// Skip this character (the 6th one)
			count = 0
			if i+1 < len(temp) {
				final += " "
			}
		}
	}

	// Remove trailing space if it exists
	for len(final) > 0 && final[len(final)-1] == ' ' {
		final = final[:len(final)-1]
	}

	return final + "\n"
}
