package channels

// Generate returns a channel that delivers nums in order and is then
// closed.
func Generate(nums ...int) <-chan int {
	return nil
}

// Square returns a channel that delivers n*n for every n received from
// in, in the same order, and is closed once in is closed.
func Square(in <-chan int) <-chan int {
	return nil
}

// Merge returns a channel that delivers every value from all of cs, in
// any order, and is closed once all of cs are closed.
func Merge(cs ...<-chan int) <-chan int {
	return nil
}
