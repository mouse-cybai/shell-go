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
	for i := 0; i < len(temp); i += 6 {
		for j := 0; j < 5; j++ {
			if i+j < len(temp) {
				final += string(temp[i+j])
			}
		}
		if i+6 < len(temp) {
			final += " "
		}
	}
	for len(final) > 0 && final[len(final)-1] == ' ' {
		final = final[:len(final)-1]
	}
	return final + "\n"
}
