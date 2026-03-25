package piscine

func FindNextPrime(nb int) int {
	// 1. Primes start at 2
	if nb <= 2 {
		return 2
	}

	// 2. Start searching from nb upwards
	for i := nb; ; i++ {
		if isPrime(i) {
			return i
		}
	}
}

// 3. Helper function (optimized IsPrime logic)
func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	// Check up to square root to avoid timeouts
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}
