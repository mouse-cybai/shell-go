package piscine

func BTreeLevalCount(root *TreeNode) int {
	if root == nil {
		return 0
	}

	leftCount := BTreeLevalCount(root.Left)
	rightCount := BTreeLevalCount(root.Right)

	if leftCount > rightCount {
		return 1 + leftCount
	}
	return 1 + rightCount
}
