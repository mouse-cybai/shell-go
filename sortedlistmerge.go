package piscine

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	if n1 == nil {
		return n2
	}
	if n2 == nil {
		return n1
	}

	current := n2
	for current != nil {
		nextToProcess := current.Next
		n1 = SortListInsert(n1, current.Data)
		current = nextToProcess
	}
	return n1

}
