package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	// 1. Handle negative numbers (as per instructions, they are excluded)
	if n < 0 {
		return
	}

	// 2. Handle the base case: 0
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// 3. Create a counter for each digit 0-9
	var counts [10]int

	// 4. Breakdown the number and count how many of each digit exists
	temp := n
	for temp > 0 {
		digit := temp % 10
		counts[digit]++
		temp = temp / 10
	}

	// 5. Print the digits in order from 0 to 9
	for digit := 0; digit <= 9; digit++ {
		// If digit '1' appeared 3 times, print '1' three times
		for i := 0; i < counts[digit]; i++ {
			z01.PrintRune(rune(digit + '0'))
		}
	}
}
