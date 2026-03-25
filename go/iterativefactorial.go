package piscine

func IterativeFactorial(nb int) int {
	// If it's negative or overflows (too big for int), return 0
	if nb < 0 || nb > 20 {
		return 0
	}
	// Factorial of 0 and 1 is always 1
	if nb == 0 || nb == 1 {
		return 1
	}

	result := 1
	for i := 1; i <= nb; i++ {
		result = result * i
	}

	return result
}
