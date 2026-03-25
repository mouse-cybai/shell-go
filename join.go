package piscine

func Join(strs []string, sep string) string {
	res := ""
	for i, s := range strs {
		res += s
		// Only add the separator if it's NOT the last element
		if i < len(strs)-1 {
			res += sep
		}
	}
	return res
}
