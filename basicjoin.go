package piscine

func BasicJoin(elems []string) string {
	res := ""

	// 1. Loop through every string in the slice
	for _, s := range elems {
		// 2. Add each string to the result
		res += s
	}

	return res
}
