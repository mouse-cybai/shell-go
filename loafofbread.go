package piscine

func LoafOfBread(str string) string {
	temp := ""
	for _, r := range str {
		if r != ' ' {
			temp += string(r)
		}
	}
	if len(temp) < 5 {
		return "Invalid Output\n"
	}

	res := ""
	count := 0
	skipNext := false

	for _, r := range str {
		if skipNext {
			skipNext = false
			if len(res) > 0 && res[len(res)-1] != ' ' {
				res += " "
			}
			continue
		}
		if r != ' ' {
			res += string(r)
			count++
			if count == 5 {
				count = 0
				skipNext = true
			}
		}
	}

	for len(res) > 0 && res[len(res)-1] == ' ' {
		res = res[:len(res)-1]
	}
	return res + "\n"
}
