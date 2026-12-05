package pointers

// Stack is a stack of ints. The zero value is an empty stack.
type Stack struct {
	items []int
}

// Push puts v on top of the stack.
func (s *Stack) Push(v int) {
	s.items = append(s.items, v)
}

// Pop removes the top value and returns it with true;
// on an empty stack it returns 0, false.
func (s *Stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Len returns the number of values on the stack.
func (s *Stack) Len() int {
	return len(s.items)
}
