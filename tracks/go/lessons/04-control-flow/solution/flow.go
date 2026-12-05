package controlflow

import "strconv"

// FizzBuzz returns "1" to n, with multiples of 3 as "Fizz", of 5 as "Buzz",
// and of both as "FizzBuzz". For n <= 0 it returns an empty slice.
func FizzBuzz(n int) []string {
	var out []string
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			out = append(out, "FizzBuzz")
		case i%3 == 0:
			out = append(out, "Fizz")
		case i%5 == 0:
			out = append(out, "Buzz")
		default:
			out = append(out, strconv.Itoa(i))
		}
	}
	return out
}

// Grade turns a score from 0 to 100 into "A" (90+), "B" (80+), "C" (70+),
// "D" (60+) or "F"; any other score is "invalid".
func Grade(score int) string {
	switch {
	case score < 0 || score > 100:
		return "invalid"
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

// DayKind returns "weekend" for Saturday and Sunday, "weekday" for Monday
// to Friday, and "unknown" otherwise.
func DayKind(day string) string {
	switch day {
	case "Saturday", "Sunday":
		return "weekend"
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		return "weekday"
	default:
		return "unknown"
	}
}
