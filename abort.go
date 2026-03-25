package piscine

func Abort(a, b, c, d, e int) int {
	nums := []int{a, b, c, d, e}

	// Simple Sort (Bubble Sort style)
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i] > nums[j] {
				nums[i], nums[j] = nums[j], nums[i]
			}
		}
	}

	// The median of 5 numbers is always the middle one (index 2)
	return nums[2]
}
