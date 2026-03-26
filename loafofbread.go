package piscine

func LoafOfBread(str string) string {
	var clean []rune
	for _, r := range str {
		if r != ' ' {
			clean = append(clean, r)
		}
	}
	if len(clean) < 5 {
		return "Invalid Output\n"
	}
	res := ""
	for i := 0; i < len(clean); i += 6 {
		for j := 0; j < 5; j++ {
			if i+j < len(clean) {
				res += string(clean[i+j])
			}
		}
		if i+6 < len(clean) {
			res += " "
		}
	}
	for len(res) > 0 && res[len(res)-1] == ' ' {
		res = res[:len(res)-1]
	}
	return res + "\n"
}
