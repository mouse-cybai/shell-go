package piscine

func RecursivePower(nb int, power int) int {
	// 1. Handle negative powers
	if power < 0 {
		return 0
	}
	// 2. Base Case: Any number to the power of 0 is 1
	if power == 0 {
		return 1
	}
	// 3. Recursive Call
	return nb * RecursivePower(nb, power-1)
}
