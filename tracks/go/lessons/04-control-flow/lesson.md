Go has one loop keyword, `for`. It takes no parentheses and always needs braces, and it covers every kind of loop:

```go
for i := 0; i < 3; i++ { ... } // the classic three-part loop
for n < 100 { n *= 2 }         // condition only: Go's "while"
for { ... }                    // forever, until break or return
for i := range 5 { ... }       // i = 0, 1, 2, 3, 4
for i, v := range items { ... } // index and element of a slice (lesson 5)
```

`break` and `continue` work as you expect. A label (`outer:` before a loop, then `break outer`) leaves a nested loop. Each iteration has its own copy of the loop variable, so a closure that captures `i` sees that iteration's value.

`if` also needs no parentheses and always braces. It can start with a short statement; the variables it declares exist only inside the `if` and its `else` branches:

```go
if n, err := strconv.Atoi(s); err != nil {
	return 0
} else if n < 0 {
	return -n
}
// n and err do not exist here
```

You will see this constantly with `err`: it keeps a temporary out of the surrounding scope. Go has no `?:` operator; write the `if`.

`switch` compares a value with each case, top to bottom, and runs the **first** that matches. Unlike C, Java or JavaScript, a case does **not fall through** into the next one, so there is no `break` to forget. A case can list several values:

```go
switch ext {
case ".jpg", ".jpeg", ".png":
	kind = "image"
case ".go":
	kind = "source"
default:
	kind = "other"
}
```

(The `fallthrough` keyword exists for the rare case you want C's behaviour.)

A switch with no value, a **tagless switch**, runs the first case whose condition is true. It is the idiomatic replacement for a long `if`/`else if` chain:

```go
switch {
case t < 0:
	return "freezing"
case t < 20:
	return "mild"
default:
	return "warm"
}
```

Cases need not be constants, and because the first true case wins, order matters: put the narrower conditions first. One gotcha: `break` inside a `switch` leaves the switch, not the `for` around it. Use a label when you mean the loop.

To turn a number into its decimal text, use `strconv.Itoa(n)` (`strconv` is the string-conversion package). `string(n)` does something else: it makes the character with code `n`.

## Assignment

In `flow.go`:

- `FizzBuzz(n int) []string` returns the numbers 1 to `n` as strings, but multiples of 3 become `"Fizz"`, multiples of 5 `"Buzz"`, and multiples of both `"FizzBuzz"`. `FizzBuzz(5)` is `["1" "2" "Fizz" "4" "Buzz"]`. For `n` of 0 or less, return an empty slice. (Start with `var out []string` and add each string with `out = append(out, s)`; lesson 5 explains it.)
- `Grade(score int) string` returns `"A"` for 90 to 100, `"B"` for 80 to 89, `"C"` for 70 to 79, `"D"` for 60 to 69 and `"F"` below 60; a score below 0 or above 100 gives `"invalid"`.
- `DayKind(day string) string` returns `"weekend"` for `"Saturday"` and `"Sunday"`, `"weekday"` for `"Monday"` to `"Friday"`, and `"unknown"` for anything else (the names must match exactly).
