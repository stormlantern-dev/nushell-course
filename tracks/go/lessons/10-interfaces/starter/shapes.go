package interfaces

// Shape is a flat figure.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle is a circle with the given radius.
type Circle struct {
	Radius float64
}

// Square is a square with sides of the given length.
type Square struct {
	Side float64
}

// Area returns the area of c.
func (c Circle) Area() float64 {
	return 0
}

// Perimeter returns the circumference of c.
func (c Circle) Perimeter() float64 {
	return 0
}

// String returns e.g. "circle with radius 2".
func (c Circle) String() string {
	return ""
}

// Area returns the area of s.
func (s Square) Area() float64 {
	return 0
}

// Perimeter returns the length of s's outline.
func (s Square) Perimeter() float64 {
	return 0
}

// String returns e.g. "square with side 3".
func (s Square) String() string {
	return ""
}

// TotalArea returns the sum of the areas of shapes.
func TotalArea(shapes []Shape) float64 {
	return 0
}
