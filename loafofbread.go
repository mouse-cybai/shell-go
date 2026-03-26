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
	for i := 0; i < len(temp); i++ {
		// If we are at a position that should be skipped (every 6th char)
		if (i+1)%6 == 0 {
			continue
		}
		final += string(temp[i])
		// Add a space after we've collected 5 chars, but ONLY if more are coming
		if len(final)%6 == 5 && i+1 < len(temp) {
			// Only add space if the NEXT char isn't the last one (and it's not a skip)
			if i+2 < len(temp) {
				final += " "
			}
		}
	}
	for len(final) > 0 && final[len(final)-1] == ' ' {
		final = final[:len(final)-1]
	}
	return final + "\n"
}
