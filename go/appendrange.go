package piscine

func AppendRange(min, max int) []int {
	// min should not be greater than max
	if min >= max {
		return nil
	}
	// inicialize an empty slice
	var results []int
	// include all within range in the loop
	for i := min; i < max; i++ {
		// add each to the slice
		results = append(results, i)
	}
	return results
}

/*
Write a function that takes an int min and an int max as parameters. The function should return a slice of ints with all the values between the min and max.

Min is included, and max is excluded.

If min is greater than or equal to max, a nil slice is returned.

make is not allowed for this exercise.

*/
