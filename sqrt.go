package piscine

func Sqrt(nb int) int {
	if nb <= 0 {
		if nb == 0 {
			return 0
		}
		return 0
	}
	if nb == 1 {
		return 1
	}

	// We start from 1 and check if i*i equals nb
	for i := 1; i <= nb/i; i++ {
		if i*i == nb {
			return i
		}
	}

	return 0
}
