package piscine

func MakeRange(min, max int) []int {
	// if min is greater than or equal to max, a nil slice is returned
	if min >= max {
		return nil
	}
	// know the size of the slice
	size := max - min

	// create a slice with the exact size "make"
	results := make([]int, size)
	// fill the slice
	for i := 0; i < size; i++ {
		results[i] = min + i
	}
	return results
}

/*
Write a function that takes an int min and an int max as parameters. The function must return a slice of ints with all the values between min and max.

Min is included, and max is excluded.

If min is greater than or equal to max, a nil slice is returned.

append is not allowed for this exercise.*/
