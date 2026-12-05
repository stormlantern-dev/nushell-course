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
}

// Values returns the values in the list, first to last.
func (l *List) Values() []int {
	return nil
}
