A **struct** groups named fields into a new type:

```go
type Point struct {
	X, Y int
}

p := Point{X: 1, Y: 2} // with field names: clear, any order, omitted fields are zero
q := Point{3, 4}       // positional: every field, in order (brittle; avoid outside tiny types)
var z Point            // the zero value: {0 0}
p.X = 10
```

Structs are values: assigning or passing one copies every field, and `==` compares them field by field.

Go has no classes and no `private` keyword. Visibility is decided by the first letter of a name, per **package**: the field `X` is exported, a field `balance` can only be used by code in the same package. That is how a type hides its state.

A **method** is a function with a **receiver**, declared next to the type (in the same package), not inside it:

```go
func (p Point) Dist() float64 {
	return math.Hypot(float64(p.X), float64(p.Y))
}
```

With a **value receiver**, `(p Point)`, the method works on a copy: assignments to `p.X` are lost when it returns. To change the receiver, use a **pointer receiver**:

```go
func (p *Point) Move(dx, dy int) {
	p.X += dx // Go follows the pointer: (*p).X
	p.Y += dy
}

p := Point{1, 2}
p.Move(1, 1) // Go passes &p for you; p is now {2 3}
```

Use a pointer receiver when the method changes the receiver, or when the struct is big enough that copying it on every call matters. A type whose methods change it usually gets pointer receivers on all its methods, so its users need not remember which is which.

Go has no constructors. By convention a function `NewT` builds a ready-to-use value, usually returning a pointer, when fields must be set from outside the package or the zero value is not enough:

```go
func NewCounter(name string) *Counter {
	return &Counter{name: name}
}
```

`&Counter{...}` creates the struct and gives you its address. Returning it is safe: the compiler keeps the value alive (on the heap) as long as anything points to it.

**Embedding** a type, a field with a type but no name, promotes its fields and methods to the outer type:

```go
type Named struct{ Name string }

func (n Named) Hello() string { return "hi, " + n.Name }

type Employee struct {
	Named  // embedded
	Salary int
}

e := Employee{Named{"Ada"}, 100}
e.Hello() // "hi, Ada": short for e.Named.Hello()
e.Name    // "Ada"
```

This is composition, not inheritance: an `Employee` is not a `Named`, and `Hello` only ever sees the `Named` inside.

For simple failures, `errors.New("insufficient funds")` makes an error value. Return it as the last result, and `nil` when all went well; the caller checks `if err != nil`.

## Assignment

In `rect.go`:

- `Area()` and `Perimeter()` return the area and the perimeter of a `Rect`.
- `Scale(f float64)` multiplies the width and the height by `f`. It is written already, but calling it changes nothing: fix it.

In `account.go`:

- Give `Account` the fields it needs: the owner's name and a balance in cents (an `int`). Keep them unexported, so that only the methods can change them.
- `NewAccount(owner string) *Account` returns a new account with balance 0; `Owner()` and `Balance()` return the two fields.
- `Deposit(amount int) error` adds `amount` to the balance. `Withdraw(amount int) error` takes it off, but only if the balance covers it; the balance may reach exactly 0. Both return an error (made with `errors.New`) for an amount of 0 or less, and `Withdraw` also when the funds are insufficient. After an error, the balance is unchanged.
