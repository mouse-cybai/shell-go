package piscine

func BtreeMin(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	for root.Left != nil {
		root = root.Left
	}
	return root
}
