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
		if i%6 == 5 {
			if i+1 < len(temp) {
				final += " "
			}
			continue
		}
		final += string(temp[i])
	}
	for len(final) > 0 && final[len(final)-1] == ' ' {
		final = final[:len(final)-1]
	}
	return final + "\n"
}
