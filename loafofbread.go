package piscine

func LoafOfBread(str string) string {
	count := 0
	for _, r := range str {
		if r != ' ' {
			count++
		}
	}

	if count == 0 {
		return "\n"
	}

	if count < 5 {
		return "Invalid Output\n"
	}

	result := ""
	letterCount := 0
	skipNext := false

	for _, r := range str {
		if skipNext {
			skipNext = false
			continue
		}

		if r == ' ' {
			continue
		}

		result += string(r)
		letterCount++

		if letterCount == 5 {
			result += ""

			letterCount++

			letterCount = 0

			skipNext = true
		}
	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}

