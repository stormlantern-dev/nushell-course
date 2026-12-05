package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// main reads an access log from standard input and prints the report as
// JSON.
func main() {
	report, err := Analyze(os.Stdin, 3)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	out, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
