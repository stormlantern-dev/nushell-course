package pointers

// Node is one element of a List.
type Node struct {
	Value int
	Next  *Node
}

// List is a singly linked list. The zero value is an empty list.
type List struct {
	head *Node
}

// Append adds v at the end of the list.
func (l *List) Append(v int) {
	node := &Node{Value: v}
	if l.head == nil {
		l.head = node
		return
	}
	n := l.head
	for n.Next != nil {
		n = n.Next
	}
	n.Next = node
}

// Values returns the values in the list, first to last.
func (l *List) Values() []int {
	var out []int
	for n := l.head; n != nil; n = n.Next {
		out = append(out, n.Value)
	}
	return out
}
