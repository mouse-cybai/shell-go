package piscine

func BTreeIsBinary(root *TreeNode) bool {
	if root == nil {
		return true
	}

	if root.Left != nil && !isAllSmaller(root.Left, root.Data) {
		return false
	}

	if root.Right != nil && !isAllGreater(root.Right, root.Data) {
		return false
	}

	// recursive
	return BTreeIsBinary(root.Left) && BTreeIsBinary(root.Right)
}

func isAllSmaller(root *TreeNode, val string) bool {
	if root == nil {
		return true
	}
	return root.Data < val && isAllSmaller(root.Left, val) && isAllSmaller(root.Right, val)
}

func isAllGreater(root *TreeNode, val string) bool {
	if root == nil {
		return true
	}
	return root.Data > val && isAllGreater(root.Left, val) && isAllGreater(root.Right, val)
}
