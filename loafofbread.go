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
		} else {
			// This is the 6th character: skip it and reset counter
			count = 0
			// Add a space only if there are more characters coming after the skip
			if i+1 < len(temp) {
				final += " "
			}
		}
	}
	// Clean up any trailing space before the newline
	for len(final) > 0 && final[len(final)-1] == ' ' {
		final = final[:len(final)-1]
	}
	return final + "\n"
}
