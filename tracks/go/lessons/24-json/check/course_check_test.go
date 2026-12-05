package orders

import (
	"encoding/json"
	"fmt"
	"maps"
	"testing"
)

const sample = `[
  {"id": "A1", "customer": "ada", "items": [{"sku": "pen", "qty": 3, "price_cents": 150}, {"sku": "ink", "qty": 1, "price_cents": 899}]},
  {"id": "B7", "customer": "bob", "items": [], "note": "gift wrap"},
  {"id": "A2", "customer": "ada", "items": [{"sku": "pad", "qty": 2, "price_cents": 425}]}
]`

func sampleOrders() []Order {
	return []Order{
		{ID: "A1", Customer: "ada", Items: []Item{{"pen", 3, 150}, {"ink", 1, 899}}},
		{ID: "B7", Customer: "bob", Items: []Item{}, Note: "gift wrap"},
		{ID: "A2", Customer: "ada", Items: []Item{{"pad", 2, 425}}},
	}
}

func TestTags(t *testing.T) {
	cases := []struct {
		order Order
		want  string
	}{
		{Order{ID: "A1", Customer: "ada", Items: []Item{{"pen", 3, 150}}},
			`{"id":"A1","customer":"ada","items":[{"sku":"pen","qty":3,"price_cents":150}]}`},
		{Order{ID: "B7", Customer: "bob", Items: []Item{}, Note: "gift wrap"},
			`{"id":"B7","customer":"bob","items":[],"note":"gift wrap"}`},
	}
	for _, tc := range cases {
		got, err := json.Marshal(tc.order)
		if string(got) != tc.want || err != nil {
			t.Errorf("json.Marshal(%+v) = %s, %v, want %s, <nil>", tc.order, got, err, tc.want)
		}
	}
}

func TestParseOrders(t *testing.T) {
	got, err := ParseOrders([]byte(sample))
	if err != nil {
		t.Fatalf("ParseOrders(sample) error: %v", err)
	}
	if g, w := fmt.Sprintf("%+v", got), fmt.Sprintf("%+v", sampleOrders()); g != w {
		t.Errorf("ParseOrders(sample) = %s, want %s", g, w)
	}

	got, err = ParseOrders([]byte(`[]`))
	if len(got) != 0 || err != nil {
		t.Errorf("ParseOrders(`[]`) = %+v, %v, want [], <nil>", got, err)
	}
}

func TestParseOrdersErrors(t *testing.T) {
	bad := []string{
		``,
		`[{"id": "A1", "customer": "ada"`,
		`{"id": "A1", "customer": "ada"}`,
		`[{"id": "A1", "customer": "ada", "items": [], "coupon": "XMAS"}]`,
		`[{"id": "A1", "customer": "ada", "items": [{"sku": "pen", "qty": 1, "price": 150}]}]`,
		`[{"id": "A1", "customer": "ada", "items": [{"sku": "pen", "qty": "1", "price_cents": 150}]}]`,
		`[{"id": "A1", "customer": "ada", "items": []}, {"customer": "bob", "items": []}]`,
	}
	for _, in := range bad {
		if got, err := ParseOrders([]byte(in)); err == nil {
			t.Errorf("ParseOrders(`%s`) = %+v, <nil>, want an error", in, got)
		}
	}
}

func TestTotalByCustomer(t *testing.T) {
	want := map[string]int{"ada": 3*150 + 899 + 2*425, "bob": 0}
	if got := TotalByCustomer(sampleOrders()); !maps.Equal(got, want) {
		t.Errorf("TotalByCustomer(sample) = %v, want %v", got, want)
	}
	if got := TotalByCustomer(nil); got == nil || len(got) != 0 {
		t.Errorf("TotalByCustomer(nil) = %v, want an empty, non-nil map", got)
	}
}

func TestSummaryJSON(t *testing.T) {
	orders := append([]Order{{ID: "Z9", Customer: "zoe", Items: []Item{{"pen", 1, 150}}}}, sampleOrders()...)
	cases := []struct {
		orders []Order
		want   string
	}{
		{orders, `{"orders":4,"totals":{"ada":2199,"bob":0,"zoe":150}}`},
		{nil, `{"orders":0,"totals":{}}`},
	}
	for _, tc := range cases {
		for range 3 { // map order is random; the output must not be
			got, err := SummaryJSON(tc.orders)
			if string(got) != tc.want || err != nil {
				t.Errorf("SummaryJSON(%d orders) = %s, %v, want %s, <nil>", len(tc.orders), got, err, tc.want)
				break
			}
		}
	}
}
