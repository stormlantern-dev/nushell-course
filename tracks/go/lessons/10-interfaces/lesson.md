An **interface** is a set of method signatures. Any type that has those methods **satisfies** the interface, automatically: there is no `implements` keyword.

```go
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

var s Shape = Rect{3, 4} // fine: Rect has both methods
fmt.Println(s.Area())    // 12
```

Because satisfaction is implicit, the code that **uses** an interface usually defines it, listing only the methods it needs, and types from other packages satisfy it without knowing. Go interfaces are therefore small, often a single method: `io.Reader` (`Read`), `io.Writer` (`Write`), `fmt.Stringer` (`String`), and `error` (`Error`). The usual advice: accept interfaces, return concrete types.

Receivers matter. If `Area` had a pointer receiver, `(r *Rect)`, only `*Rect` would satisfy `Shape`, and `var s Shape = Rect{3, 4}` would not compile. To have the compiler confirm that a type satisfies an interface, write `var _ Shape = Rect{}`.

`fmt.Stringer` is the interface `fmt` looks for when it prints a value. Give a type a `String() string` method, and `Println`, `%v` and `%s` use it:

```go
func (r Rect) String() string { return fmt.Sprintf("%gx%g rect", r.W, r.H) }

fmt.Println(Rect{3, 4}) // 3x4 rect
```

An interface value holds two things: a concrete type and a value of that type. The empty interface, `any` (short for `interface{}`), is satisfied by every type. To get the concrete value back out, use a **type assertion**, in the comma-ok form unless a wrong type should panic:

```go
var v any = "hi"
s, ok := v.(string)          // "hi", true
_, isInt := v.(int)          // false; v.(int) without ok would panic
st, ok := v.(fmt.Stringer)   // asserting to an interface: has v a String method?
```

A **type switch** does this for several types at once. In each single-type case, `x` has that case's type:

```go
switch x := v.(type) {
case nil:
	return "nothing"
case string:
	return "a string of " + strconv.Itoa(len(x)) + " bytes"
case int, int64:
	return "an integer" // with several types, x stays an `any`
default:
	return fmt.Sprintf("a %T", x) // %T prints the type
}
```

Cases are tried in order and the first match wins. A value can satisfy several interface cases, so put the more specific ones first.

The **nil interface gotcha**: an interface value is nil only when it holds no type and no value. A nil pointer stored in an interface makes a non-nil interface:

```go
var p *Rect     // nil
var s Shape = p // s holds (type *Rect, value nil)
fmt.Println(s == nil) // false
```

This bites most with `error`: a function that returns a nil `*MyError` as its `error` result returns something that is not `nil`. Return a literal `nil` instead.

## Assignment

In `shapes.go`, make `Circle` and `Square` satisfy `Shape`:

- `Area()` and `Perimeter()` for both (`math.Pi` is π).
- `String()` returns `"circle with radius 2"` and `"square with side 3"`. Use `fmt.Sprintf` with `%g`, which prints `2.0` as `2` and `1.5` as `1.5`.
- `TotalArea(shapes []Shape) float64` returns the sum of the areas.

In `describe.go`, `Describe(v any) string` uses a type switch to return:

- for `nil`: `"nothing"`
- for an `int`: `"int 42"`
- for a `string`: `string "hi"`, quoted with `%q`
- for any `Shape`: `"shape with area 12.57"` (`%.2f`)
- for any other `fmt.Stringer`: the result of its `String()`
- for anything else: `"other: float64"`, the type printed with `%T`
