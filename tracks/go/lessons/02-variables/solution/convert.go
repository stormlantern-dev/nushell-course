package variables

import "fmt"

// BoilingPointC is the boiling point of water at sea level, in Celsius.
const BoilingPointC = 100

// CelsiusToFahrenheit converts a temperature: F = C × 9/5 + 32.
func CelsiusToFahrenheit(c int) float64 {
	return float64(c)*9/5 + 32
}

// Describe returns a sentence like "Ada is 36 years old".
func Describe(name string, age int) string {
	return fmt.Sprintf("%s is %d years old", name, age)
}
