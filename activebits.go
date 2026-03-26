package piscine

func ActiveBits(n int) int {
	count := 0
	// If the number is negative, we handle the bits of its absolute value 
	// or use a loop that terminates when n is 0.
	if n < 0 {
		n = -n
	}
	for n > 0 {
		if n%2 == 1 {
			count++
		}
		n /= 2
	}
	return count
}
