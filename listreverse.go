package piscine

func ListReverse(l *List) {
	var prev *NodeL
	current := l.Head

	for current != nil {
		next := current.next
		current.Next = prev
		prev = current
		current = next
	}
	l.Head = prev

}
