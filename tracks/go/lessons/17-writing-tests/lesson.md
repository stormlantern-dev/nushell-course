So far the course wrote the tests. Now you do. Go's testing is built in: no framework to choose, no assertion library. A test is a function in a file ending in **`_test.go`**, in the same package as the code:

```go
// sum_test.go
package calc

import "testing"

func TestSum(t *testing.T) {
	got := Sum(2, 3)
	if got != 5 {
		t.Errorf("Sum(2, 3) = %d, want 5", got)
	}
}
```

`go test` finds every function named `TestXxx` with a `*testing.T` parameter and runs it. `_test.go` files are only compiled for tests, never into your program.

There is no `assertEqual`. You compare with plain `if` and report with:

- `t.Errorf(...)`: mark the test failed, log the message, and **keep going**, so one run shows every broken case.
- `t.Fatalf(...)`: mark it failed and **stop this test** now. Use it when continuing makes no sense, e.g. a setup step failed or a slice is too short to index.

The message convention is `Func(args) = got, want want`: whoever reads a failure sees the input, the actual and the expected value without opening the test.

## Table-driven tests

Instead of one test function per case, Go code lists the cases in a table and loops over them:

```go
func TestAbs(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"positive", 3, 3},
		{"negative", -3, 3},
		{"zero", 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Abs(tc.in); got != tc.want {
				t.Errorf("Abs(%d) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}
```

A new case is one line. `t.Run` makes each row a **subtest** with its own name (`TestAbs/negative`), so failures say which row broke, and a `t.Fatalf` stops only that row.

## Running tests

```
go test              # all tests in this package
go test -v           # list every test and subtest, passing ones too
go test -run Abs     # only tests whose name matches the regexp
go test -run 'Abs/neg'   # only that subtest
go test ./...        # every package in the module
```

## What makes a test good

A test is only useful if it **fails when the code is wrong**. A test that calls the function and checks nothing passes on every bug. This lesson's checker measures that directly: it runs your tests against the correct `Slugify` (they must pass) and then against several copies with a planted bug, called **mutants** (each one must make at least one of your tests fail). Think in rules, not examples: for each sentence of the specification, which input would expose code that ignores it? Edges matter most: the start and end of the input, empty input, repeated characters.

## Assignment

`slugify.go` holds a finished, correct `Slugify(s string) string`. Read its doc comment: letters are lowercased, letters and digits are kept, every run of other characters becomes a single `-`, and the result never starts or ends with `-`.

Write the tests in `slugify_test.go`. The starter has a table with one case; it catches only one of the four planted bugs. Add cases (ideally as named subtests with `t.Run`) until `check` reports every bug caught. Run `go test -v` to see your tests pass on the real code first.
