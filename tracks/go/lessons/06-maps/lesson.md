A map is Go's built-in hash table, `map[K]V`. The key can be any comparable type: strings, numbers, booleans, pointers, and structs or arrays of those, but not slices or maps.

```go
ages := map[string]int{"ada": 36, "ken": 8} // literal
counts := make(map[string]int)               // empty, ready to use
counts["go"]++                               // the missing key reads as 0, so this sets it to 1
ages["bob"] = 51
delete(ages, "ken") // no error if the key is absent
fmt.Println(len(ages))
```

Reading a missing key is not an error: you get the value type's **zero value**. That makes counting and grouping one-liners (`counts[w]++`, `groups[k] = append(groups[k], v)`), but it also means `ages["zoe"]` is `0` whether Zoe is 0 years old or not in the map. To tell the two apart, use the **comma-ok** form:

```go
if age, ok := ages["zoe"]; ok {
	fmt.Println("zoe is", age)
} else {
	fmt.Println("no zoe")
}
```

`range` over a map gives each key and value:

```go
for name, age := range ages {
	fmt.Println(name, age)
}
```

The iteration **order is not specified**, and Go randomises it on purpose so that no code comes to depend on it: run the loop twice and you may see two orders. When you need an order, collect the keys and sort them:

```go
names := slices.Sorted(maps.Keys(ages)) // the keys, sorted
for _, name := range names {
	fmt.Println(name, ages[name])
}
```

The same goes for logic: if your result could depend on which key the loop sees first (two words with the same count, say), add a rule that decides, so the answer is the same every run.

The zero value of a map is **nil**. A nil map behaves like an empty map when you read from it, take its `len` or `range` over it, but **writing to it panics**:

```go
var m map[string]int
fmt.Println(m["x"]) // 0
m["x"] = 1          // panic: assignment to entry in nil map
```

Create a map with `make` or a literal before you store into it. A struct field or a `var` of map type starts out nil, which makes this the most common way to meet that panic.

A map value refers to its table, like a slice refers to its array: a function that receives a map and writes to it changes the caller's map. To return a changed version and leave the input alone, build a new map (`maps.Clone(m)` copies a whole map).

For splitting text, `strings.Fields(s)` splits on any run of whitespace (spaces, tabs, newlines) and drops the empty pieces; `strings.ToLower(s)` lowercases.

## Assignment

In `words.go`:

- `WordCount(text string) map[string]int` counts each word in `text`. Words are separated by whitespace (`strings.Fields`) and counted in lowercase: `WordCount("Go go GO stop")` is `map[go:3 stop:1]`. Punctuation stays part of the word. Text without words gives an empty map, not nil.
- `MostCommon(counts map[string]int) (word string, n int)` returns the word with the highest count and that count. On a tie, return the word that comes first alphabetically (plain `<` on strings), so the answer does not depend on map order. An empty map gives `"", 0`.
- `Merge(a, b map[string]int) map[string]int` returns a new map with the counts of both added up: merging `{x:1 y:2}` and `{y:3}` gives `{x:1 y:5}`. It must not change `a` or `b`.
