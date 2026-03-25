package piscine

func Compact(ptr *[]string) int {
	a := *ptr
	count := 0
	var result []string
	for _, v := range a {
		if v != "" {
			result = append(result, v)
			count++
		}
	}
	*ptr = result
	return count
}
