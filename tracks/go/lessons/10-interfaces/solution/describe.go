package interfaces

import "fmt"

// Describe returns a short description of v: "nothing" for nil, "int 42",
// `string "hi"`, "shape with area 12.57", the String() of any other
// fmt.Stringer, and "other: <type>" for anything else.
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nothing"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case Shape:
		return fmt.Sprintf("shape with area %.2f", x.Area())
	case fmt.Stringer:
		return x.String()
	default:
		return fmt.Sprintf("other: %T", x)
	}
}
