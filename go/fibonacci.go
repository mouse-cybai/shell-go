package piscine

func Fibonacci(index int) int {
	// 1. Handle negative index
	if index < 0 {
		return -1
	}
	// 2. Base Case: Index 0 returns 0
	if index == 0 {
		return 0
	}
	// 3. Base Case: Index 1 returns 1
	if index == 1 {
		return 1
	}
	// 4. Recursive Call: F(n) = F(n-1) + F(n-2)
	return Fibonacci(index-1) + Fibonacci(index-2)
}
