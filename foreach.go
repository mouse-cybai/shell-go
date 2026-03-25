package piscine

func ForEach(f func(int), a []int) {
	// 1. Loop through the slice 'a'
	for _, value := range a {
		// 2. Apply the function 'f' to the 'value'
		f(value)
	}
}
