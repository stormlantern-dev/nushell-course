So far every lesson was one package in one directory. Real programs are split into several packages, and the rules for that are short.

**A package is a directory.** All `.go` files in one directory belong to the same package and see each other's names; there are no per-file imports of your own code. A directory holds exactly one package (test files may add a `_test` variant). The package name is conventionally the last element of the directory path: short, lower case, no underscores, and not `util` or `common`.

**The module gives the import path.** `go.mod` says `module packages`. A package in the directory `internal/inventory` of that module is imported as

```go
import "packages/internal/inventory"
```

and used by its package name: `inventory.New()`. On a public module the name is a URL-like path (`github.com/you/shop`), so the import becomes `github.com/you/shop/internal/inventory`. Go has no relative imports and no cyclic imports: if `a` imports `b`, `b` cannot import `a`. A cycle usually means a third package is missing.

## Exported and unexported

Go has no `public` or `private`. A name that starts with a **capital letter** is exported, visible to other packages; anything else is visible only inside its own package. That holds for functions, types, constants, variables, struct fields and methods alike:

```go
type Inventory struct {
	counts map[string]int // unexported: only package inventory can touch it
}

func New() *Inventory { ... } // exported: inventory.New()
```

Unexported fields are how you keep invariants: other packages cannot reach into `counts` and put a negative number in it; they must go through your methods. That is also why such a type gets a constructor: from outside, `inventory.Inventory{}` cannot set the field.

## internal/

A package under a directory named `internal` can only be imported by code rooted at the parent of that `internal`. `packages/internal/inventory` is importable by everything in this module and by nothing outside it. Use `internal/` for code that you want to split into packages without promising it as an API to the world: you can change it freely later.

## Documentation

A comment directly above `package` is the **package doc**, starting with "Package inventory ...". A comment directly above an exported name documents it, starting with that name. `go doc ./internal/inventory` and pkg.go.dev show these comments; there is no separate doc syntax.

The `go` command works on package patterns: `go build ./...` builds every package in the module, `go test ./...` tests them all, and `go run .` runs the `main` package in the current directory.

## Assignment

Implement package `inventory` in `internal/inventory/inventory.go`:

- `New() *Inventory` returns an empty inventory; keep the counts in an unexported field.
- `Add(name string, qty int)` puts `qty` more in stock; a `qty` of 0 or less changes nothing.
- `Remove(name string, qty int) error` takes `qty` out. With fewer than `qty` in stock (also for an unknown item) it changes nothing and returns an error that wraps `ErrNotEnough`, so `errors.Is` finds it.
- `Count(name string) int`, `Total() int` (all units), and `Items() []string` (names with a count above 0, sorted).

Then use it from `main.go`: import it, stock 3 apples and 2 pears, remove 1 apple, try to remove 5 pears and print the error, and print every item with its count and the total. Run it with `go run .`.
