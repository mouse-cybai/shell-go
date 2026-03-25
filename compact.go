package piscine

func Compact(ptr *[]string) int {
	a := *ptr
	count := 0
	
	// Create a temporary slice for the non-empty values
	var result []string
	
	for _, v := range a {
		if v != "" {
			result = append(result, v)
			count++
		}
	}
	
	// Update the original slice through the pointer
	*ptr = result
	return count
}
