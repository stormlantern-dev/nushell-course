Go is **statically typed**: every variable has a type, fixed when the program compiles.

```go
var count int          // declared, not set: the zero value 0
var name string = "Go" // declared and set
city := "Utrecht"      // short form inside functions: the type is inferred (string)
```

Every type has a **zero value**, so a variable is never "uninitialised": `0` for numbers, `""` for strings, `false` for `bool`, and `nil` for pointers, slices, maps, channels, functions and interfaces.

The basic types you meet most: `int`, `float64`, `string`, `bool`, `byte` (an alias for `uint8`) and `rune` (an alias for `int32`, one Unicode code point).

Go never converts between types silently. Mixing `int` and `float64` is a compile error; you convert explicitly with the type's name:

```go
n := 3
f := float64(n) / 2 // 1.5
i := int(2.9)       // 2: the fraction is cut off
```

**Constants** are fixed at compile time, so their value must be a literal or an expression of other constants (`const Hour = 60 * Minute`), never the result of a function call: `const r = math.Sqrt(2)` does not compile, a variable (`r := math.Sqrt(2)`) does. Untyped constants such as `const Pi = 3.14159` take whatever numeric type the context needs. A group of related constants often uses `iota`, which counts up from 0:

```go
const (
	Small = iota // 0
	Medium       // 1
	Large        // 2
)
```

`fmt.Sprintf` formats like `Println` but returns the string. Common verbs: `%d` (integer), `%s` (string), `%v` (any value), `%.1f` (float, one decimal).

Every file imports the packages it uses itself, right below its `package` line. The starter `convert.go` imports nothing yet, so to call `fmt.Sprintf` you add `import "fmt"`. Several imports go in one group:

```go
import (
	"fmt"
	"strings"
)
```

An import you do not use is a compile error, and so is a local variable you never use.

This lesson has no `main` to run: the checker calls your functions directly, the way tests do. You can still run `go build` to see whether it compiles.

## Assignment

In `convert.go`:

- `CelsiusToFahrenheit(c int) float64` returns the temperature in Fahrenheit (`F = C × 9/5 + 32`). `CelsiusToFahrenheit(21)` is `69.8`.
- `Describe(name string, age int) string` returns e.g. `"Ada is 36 years old"`.
- In the starter, the constant `BoilingPointC` is `0`. Change its value to `100`, the boiling point of water in Celsius. (Just the number: a constant cannot be the result of a function call.)
