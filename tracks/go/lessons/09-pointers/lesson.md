A **pointer** holds the address of a value. `&x` takes the address of `x`; `*p` reads or writes the value `p` points to. A pointer to an `int` has the type `*int`.

```go
x := 1
p := &x // p is a *int
*p = 2  // x is now 2
fmt.Println(x, *p) // 2 2
```

There is no pointer arithmetic (`p++` does not compile) and memory is garbage-collected, so it is safe to return the address of a local variable: the value lives as long as something points to it.

Go passes **every argument by value**: the function receives a copy. Passing an `int` or a struct copies it, so changes inside the function stay there. Pass a pointer to let a function change the caller's variable:

```go
func reset(n int)   { n = 0 }  // changes its own copy: no effect outside
func resetP(n *int) { *n = 0 } // changes the variable n points to

v := 5
reset(v)   // v is still 5
resetP(&v) // v is 0
```

Slices, maps and channels already refer to shared data, so a copy of one sees the same elements. A slice's length lives in its header, though: a function that appends must return the new slice (or take a `*[]T`).

When to use a pointer:

- a function or method must change the value (the pointer receivers of the last lesson);
- the value is large and copying it on every call would be wasteful;
- you need to say "no value": a pointer can be `nil`;
- the value must not be copied, for example because it contains a `sync.Mutex`.

For small values that are only read, pass the value itself: it is simpler, and often faster.

The zero value of a pointer is **nil**. Reading or writing through a nil pointer panics at run time ("invalid memory address or nil pointer dereference"), so check pointers that may be nil before you follow them.

`new(T)` allocates a zero `T` and returns a `*T`. `&T{...}` does the same with fields set, and is what you will mostly see:

```go
n := new(int)   // *int pointing at a 0
c := &Counter{} // *Counter
```

Pointers make linked structures natural. A node points to the next one, and `nil` marks the end:

```go
type Node struct {
	Value int
	Next  *Node
}

for n := head; n != nil; n = n.Next {
	fmt.Println(n.Value)
}
```

On a struct pointer, `n.Next` is short for `(*n).Next`: Go follows the pointer for you when you select a field or call a method.

Good Go types are ready to use as their zero value: `var b strings.Builder` and `var mu sync.Mutex` need no constructor. A nil slice field is an empty stack; a nil `head` is an empty list. The types in this lesson work that way, so their methods need pointer receivers: they change the struct they are called on.

## Assignment

- In `swap.go`, `Swap(a, b *int)` exchanges the values that `a` and `b` point to: after `Swap(&x, &y)`, `x` holds what `y` held and the other way round.
- In `stack.go`, `Stack` is a stack of ints whose zero value is an empty stack. `Push(v int)` puts `v` on top. `Pop() (int, bool)` removes the top value and returns it with `true`, or returns `0, false` if the stack is empty. `Len() int` returns the number of values.
- In `list.go`, `List` is a singly linked list whose zero value is empty. `Append(v int)` adds `v` at the end; `Values() []int` returns all values from first to last.
