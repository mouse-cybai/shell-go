package piscine

func ReverseMenuIndex(menu []string) []string {
	res := make([]string, len(menu))
	for i := 0; i < len(menu); i++ {
		res[i] = menu[len(menu)-1-i]
	}
	return res
}
