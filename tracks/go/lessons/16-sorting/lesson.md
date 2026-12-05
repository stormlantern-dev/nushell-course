The `slices` package (Go 1.21) has generic sorting and searching for any slice. It replaced most uses of the older `sort` package, which you will still see in existing code (`sort.Slice`, `sort.Ints`).

```go
nums := []int{5, 2, 8, 1}
slices.Sort(nums) // [1 2 5 8], in place
```

`slices.Sort` works for any `cmp.Ordered` element: numbers and strings. It sorts **in place** and returns nothing. If the caller's slice must stay as it was, sort a copy: `out := slices.Clone(s)`. Forgetting this is the classic bug: a function that "returns a sorted list" and quietly reorders its caller's data, because a slice argument shares the caller's backing array.

## Custom order

`slices.SortFunc` takes a comparison function that returns a negative number if `a` comes first, positive if `b` comes first, and 0 if they are equal for sorting purposes. `cmp.Compare` produces exactly that for ordered values:

```go
slices.SortFunc(people, func(a, b Person) int {
	return cmp.Compare(a.Age, b.Age) // youngest first
})
```

Swap the arguments, `cmp.Compare(b.Age, a.Age)`, for descending order. For several keys, compare the first and only look at the next one when it is a tie. `cmp.Or` returns its first non-zero argument, which reads well:

```go
return cmp.Or(
	cmp.Compare(a.Last, b.Last),
	cmp.Compare(a.First, b.First),
)
```

## Stable sorting

`SortFunc` is fast but **not stable**: elements that compare equal may end up in any order. When equal elements must keep their original order (sort by length, but keep words of the same length as they were), use `slices.SortStableFunc`. Small inputs often come out stable by luck, which is why this bug survives tests with five elements.

## Searching

- `slices.Contains(s, v)` and `slices.Index(s, v)` scan for a value (`Index` gives -1 if absent); `slices.IndexFunc(s, f)` finds the first element for which `f` is true.
- `slices.BinarySearch(sorted, v)` finds a value in a **sorted** slice in O(log n) and returns the position and whether it is there; the position is also where `v` would be inserted.

```go
i, found := slices.BinarySearch([]int{10, 20, 30}, 25) // 2, false
```

## Maps

Map iteration order is unspecified, and Go deliberately randomises it so that nobody comes to depend on it. To process keys in order, collect and sort them. `maps.Keys(m)` returns an **iterator** over the keys (lesson 18 covers iterators), and `slices.Sorted` collects an iterator into a sorted slice:

```go
for _, k := range slices.Sorted(maps.Keys(m)) {
	fmt.Println(k, m[k])
}
```

## Assignment

In `sorting.go`, without changing the input slices:

- `Leaderboard(players []Player) []Player` returns the players sorted by `Score`, highest first, and players with equal scores by `Name`, A to Z.
- `Rank(players []Player, name string) int` returns the 1-based position of `name` on the leaderboard, or 0 if no player has that name.
- `ByLength(words []string) []string` returns the words sorted by length, shortest first; words of equal length keep their original order.
- `SortedKeys(m map[string]int) []string` returns the map's keys sorted A to Z.
