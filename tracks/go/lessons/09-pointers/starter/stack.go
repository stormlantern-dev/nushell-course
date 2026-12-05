package pointers

// Stack is a stack of ints. The zero value is an empty stack.
type Stack struct {
	items []int
}

// Push puts v on top of the stack.
func (s *Stack) Push(v int) {
}

// Pop removes the top value and returns it with true;
// on an empty stack it returns 0, false.
func (s *Stack) Pop() (int, bool) {
	return 0, false
}

// Len returns the number of values on the stack.
func (s *Stack) Len() int {
	return 0
}
