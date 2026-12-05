Welcome! This course runs the **real Go toolchain** inside a Linux that runs in your browser tab. The editor above the terminal holds your code; the terminal below it is a [Nushell](https://www.nushell.sh/) shell where you run `go`.

Every Go program starts in a **package**. A program you can run is in `package main`, and it starts in the function `main`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")
}
```

- `import "fmt"` brings in the standard library's formatting package.
- `fmt.Println` prints its arguments, separated by spaces, and ends the line.
- Names that start with a capital letter (`Println`) are **exported**: other packages can use them.

Next to `main.go` is `go.mod`. It makes this directory a **module**: a unit of code with a name (`module hello`) and the Go version it was written for. Every command you run here (`go run .`, `go test`, `go build`) works on the module in the current directory.

Run the program with the **Run** button, or type it in the terminal:

```
go run .
```

`go run` compiles the program to a temporary binary and runs it. The first build of a lesson takes a few seconds: the compiler itself runs inside the emulated Linux.

## Assignment

Make the program print exactly two lines:

```
Hello, Go!
I am learning Go in my browser.
```

Save with Ctrl+S (the editor also saves by itself), run it, then press **Check** (or type `check`).
