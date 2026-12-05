package interfaces

// Describe returns a short description of v: "nothing" for nil, "int 42",
// `string "hi"`, "shape with area 12.57", the String() of any other
// fmt.Stringer, and "other: <type>" for anything else.
func Describe(v any) string {
	return ""
}
