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
	for i := 0; i < len(clean); i++ {
		if i != 0 && i%6 == 5 {
			continue
		}
		res += string(clean[i])
		if len(res) > 0 && (len(res)+1)%6 == 0 && i+2 < len(clean) {
			res += " "
		}
	}
	for len(res) > 0 && res[len(res)-1] == ' ' {
		res = res[:len(res)-1]
	}
	return res + "\n"
}
