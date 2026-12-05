A sentinel like `ErrNotFound` says **what** went wrong, but carries no details. When the caller needs data (which field, which file, which HTTP status), define your own **error type**: any type with an `Error() string` method satisfies the `error` interface. There is no `implements` keyword; having the method is enough.

```go
type NotFoundError struct {
	Name string
}

func (e *NotFoundError) Error() string {
	return e.Name + " not found"
}

func find(name string) error {
	return &NotFoundError{Name: name}
}
```

Error types usually have a **pointer receiver** and are returned as a pointer, `&NotFoundError{...}`. That matters for the next step, because the caller has to ask for exactly that type.

## errors.As

`errors.Is` compares against one value. `errors.As` searches the error's chain for a **type** and, when it finds one, stores it in your variable:

```go
var nf *NotFoundError
if errors.As(err, &nf) {
	fmt.Println("missing:", nf.Name) // the fields are yours to use
}
```

You pass a pointer to a variable of the type you look for, here a `*NotFoundError`, so `&nf` is a `**NotFoundError`. Like `errors.Is`, it looks through every layer added with `%w`. A type switch or `err.(*NotFoundError)` only checks the outermost error and breaks as soon as someone wraps it. Since Go 1.26 there is also a generic form, `nf, ok := errors.AsType[*NotFoundError](err)`.

## errors.Join

Validation wants to report **every** problem, not stop at the first. `errors.Join(errs...)` combines errors into one. Its message is the messages joined by newlines, and `errors.Is` and `errors.As` search all of them. It skips nil arguments and returns nil when nothing is left, so a validator can collect into a slice and always end with `return errors.Join(problems...)`.

A joined error has a method `Unwrap() []error` that gives the parts back, if you need them all.

## The nil-pointer gotcha

An interface value is nil only when it holds **no type and no value**. This compiles and is wrong:

```go
func check() error {
	var fe *FieldError // nil pointer
	if bad {
		fe = &FieldError{...}
	}
	return fe // never nil: an error holding a (*FieldError)(nil)
}
```

The caller's `err != nil` is true even when nothing went wrong. Return a literal `nil` on the success path, or keep your variables of type `error`.

## Assignment

In `validate.go`:

- `(*FieldError).Error()` returns `Field: Problem`, e.g. `email: must contain @`.
- `Validate(u User) error` returns nil for a valid user, otherwise every problem as a `*FieldError`, combined with `errors.Join`, in this order: `name` with problem `is required` if `Name` is empty or only spaces; `email` with `must contain @` if `Email` has no `@`; `age` with `must be between 0 and 150` if `Age` is outside 0 to 150.
- `FirstBadField(err error) (string, bool)` uses `errors.As` to find the first `*FieldError` in `err`, however it was wrapped or joined, and returns its `Field` and true; otherwise `""` and false.
