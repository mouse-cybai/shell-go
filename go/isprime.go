package piscine

func IsPrime(nb int) bool {
	// 1. Rejection: 1 and below are not prime
	if nb <= 1 {
		return false
	}
	// 2. Optimization: Check only up to the square root
	// We use i*i <= nb to avoid the time-out
	for i := 2; i*i <= nb; i++ {
		if nb%i == 0 {
			return false
		}
	}

	return true
}
