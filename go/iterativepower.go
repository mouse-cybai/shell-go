package piscine

func IterativePower(nb int, power int) int {
	if power < 0 {
		return 0
	}
	results := 1
	for i := 0; i < power; i++ {
		results *= nb
	}
	return results
}
