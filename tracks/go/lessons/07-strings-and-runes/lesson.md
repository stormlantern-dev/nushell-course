A Go `string` is an **immutable sequence of bytes**. By convention, and in all Go source code, those bytes are UTF-8, but the type does not enforce it. Three consequences surprise people coming from other languages:

- `len(s)` counts **bytes**, not characters. `len("héllo")` is 6, because `é` takes two bytes in UTF-8.
- Indexing gives a **byte**: in `"héllo"`, `s[1]` is `0xC3`, the first half of `é`. Slicing (`s[i:j]`) also counts bytes and can cut a character in two.
- A string cannot change: `s[0] = 'H'` does not compile. You build a new string instead.

A **rune** is one Unicode code point; the type `rune` is an alias for `int32`. Rune literals use single quotes: `'é'`, `'世'`, `'\n'`. Double quotes make a string.

`range` over a string decodes the UTF-8 for you. The index is the **byte** offset where each rune starts, the value is the rune:

```go
for i, r := range "héllo" {
	fmt.Println(i, string(r)) // 0 h, 1 é, 3 l, 4 l, 5 o
}
```

Convert to `[]rune` when you need to index or change characters, and back with `string(...)`:

```go
r := []rune("héllo") // 5 runes
r[0] = 'H'
s := string(r)       // "Héllo"
```

Both conversions copy. To count runes without copying, use `utf8.RuneCountInString(s)` from `unicode/utf8`. Know the limit, too: a rune is a code point, not always what a reader sees as one character. `"é"` (an `e` plus a combining accent) shows as `é` but is two runes. This lesson ignores such cases.

Because strings are immutable, `s += x` in a loop copies the whole string every time: quadratic work for long strings. Build text piece by piece with a `strings.Builder`, whose zero value is ready to use:

```go
var b strings.Builder
for i := 3; i > 0; i-- {
	fmt.Fprintf(&b, "%d... ", i)
}
b.WriteString("go")
b.WriteRune('!')
fmt.Println(b.String()) // 3... 2... 1... go!
```

The `strings` package has the usual tools, all returning new strings or plain values: `ToUpper`, `ToLower`, `TrimSpace`, `Split`, `Fields`, `Join`, `Contains`, `HasPrefix`, `Index`, `ReplaceAll`, `Repeat`. Tests on a single rune live in `unicode`: `unicode.IsLetter(r)`, `unicode.IsDigit(r)`, `unicode.IsSpace(r)`, `unicode.ToLower(r)`. They know all of Unicode, not just ASCII.

One trap: `string(65)` is `"A"`, the character with code 65, not `"65"`. Use `strconv.Itoa(65)` for the number as text.

## Assignment

In `text.go`:

- `ReverseString(s string) string` reverses `s` character by character (by rune), so it works for any text: `ReverseString("héllo")` is `"olléh"` and `ReverseString("Hello, 世界")` is `"界世 ,olleH"`.
- `IsPalindrome(s string) bool` reports whether `s` reads the same backwards, looking only at its letters and ignoring case: `"A man, a plan, a canal: Panama"` is a palindrome. Spaces, punctuation and digits are skipped. A string without letters counts as a palindrome.
- `Lengths(s string) (bytes, runes int)` returns the length of `s` in bytes and in runes: `Lengths("héllo")` is `6, 5`.
