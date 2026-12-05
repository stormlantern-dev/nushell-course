`encoding/json` converts between JSON and Go values. `json.Marshal(v)` returns the JSON bytes; `json.Unmarshal(data, &v)` fills `v`, which you pass as a pointer.

Only **exported** fields (capitalised) take part; lowercase fields are invisible to the package. By default the JSON key is the field name. A **struct tag**, a string literal after the field's type, sets it:

```go
type User struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email,omitempty"` // left out when ""
	Password string    `json:"-"`               // never encoded
	Created  time.Time `json:"created"`
}
```

`omitempty` drops a field whose value is empty: `0`, `""`, `false`, `nil`, or an empty slice or map. Keep that in mind for numbers: with `omitempty`, a real `0` disappears too.

## Decoding

`Unmarshal` is forgiving in ways that surprise:

- Key matching is **case-insensitive**: `"NAME"` fills `Name`.
- **Unknown keys are ignored** silently, and **missing keys** leave the field at its zero value. A typo in a key gives you an empty field, not an error.
- A type mismatch (`"qty": "1"` into an `int`) is an error.

When input comes from outside, be stricter. `json.Decoder` reads from an `io.Reader` and has options, among them `DisallowUnknownFields`:

```go
dec := json.NewDecoder(bytes.NewReader(data))
dec.DisallowUnknownFields()
if err := dec.Decode(&users); err != nil {
	return nil, err
}
```

Required fields you still check yourself after decoding.

## Structs or maps

For a known shape, decode into a struct. For arbitrary JSON, decode into `map[string]any` (or `any`): objects become `map[string]any`, arrays `[]any`, and **every number becomes `float64`**. So `m["count"].(int)` panics; you need `m["count"].(float64)`, and integers above 2^53 lose precision. To keep them exact, decode into an integer field, or use `dec.UseNumber()`.

`time.Time` encodes as an RFC 3339 string (`"2026-12-05T10:00:00Z"`) and decodes from one; other formats need a custom type with its own `UnmarshalJSON`.

## Encoding

`Marshal` writes struct fields in declaration order, and **map keys sorted**, so the output is stable even though Go's map iteration order is random. A nil slice encodes as `null` and an empty one as `[]`; if clients expect an array, make sure it is not nil. `json.MarshalIndent(v, "", "  ")` pretty-prints.

## Assignment

In `orders.go`:

- Add JSON tags to `Item` (`sku`, `qty`, `price_cents`) and `Order` (`id`, `customer`, `items`, and `note`, omitted when empty).
- `ParseOrders(data []byte) ([]Order, error)` decodes a JSON array of orders. It returns an error for invalid JSON, for keys that `Order` or `Item` do not have, and for an order without an `id`.
- `TotalByCustomer(orders []Order) map[string]int` sums `qty × price_cents` per customer. Every customer with an order is in the map, also with a total of 0; no orders gives an empty, non-nil map.
- `SummaryJSON(orders []Order) ([]byte, error)` returns `{"orders":3,"totals":{"ada":2199,"bob":0}}`: the number of orders and the totals, customers in alphabetical order, no spaces.
