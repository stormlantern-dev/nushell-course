package model

// Rect is a rectangle.
type Rect struct {
	Width, Height float64
}

// Area returns the area of r.
func (r Rect) Area() float64 {
	return r.Width * r.Height
}

// Perimeter returns the length of r's outline.
func (r Rect) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Scale multiplies the width and the height by f.
func (r *Rect) Scale(f float64) {
	r.Width *= f
	r.Height *= f
}
