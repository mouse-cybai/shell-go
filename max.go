package piscine

func Max(a []int) int {
	if len(a) == 0 {
		return 0
	}
	maxVal := a[0]
	for _, v := range a {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}
