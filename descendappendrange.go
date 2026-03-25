package piscine

func DescendAppendRange(max, min int) []int {
	res := []int{} // Initialize as an empty slice to avoid nil
	for i := max; i > min; i-- {
		res = append(res, i)
	}
	return res
}
