package orders

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Item is one line of an order. In JSON: "sku", "qty", "price_cents".
type Item struct {
	SKU        string `json:"sku"`
	Qty        int    `json:"qty"`
	PriceCents int    `json:"price_cents"`
}

// Order is a customer's order. In JSON: "id", "customer", "items", and
// "note", which is left out when empty.
type Order struct {
	ID       string `json:"id"`
	Customer string `json:"customer"`
	Items    []Item `json:"items"`
	Note     string `json:"note,omitempty"`
}

// ParseOrders decodes a JSON array of orders. It returns an error for
// invalid JSON, for fields that Order and Item do not have, and for an
// order without an id.
func ParseOrders(data []byte) ([]Order, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var orders []Order
	if err := dec.Decode(&orders); err != nil {
		return nil, err
	}
	for i, o := range orders {
		if o.ID == "" {
			return nil, fmt.Errorf("order %d: missing id", i+1)
		}
	}
	return orders, nil
}

// TotalByCustomer returns, per customer, the sum of qty × price_cents
// over all their orders' items. Every customer with an order is in the
// map, also when their total is 0.
func TotalByCustomer(orders []Order) map[string]int {
	totals := make(map[string]int)
	for _, o := range orders {
		sum := 0
		for _, it := range o.Items {
			sum += it.Qty * it.PriceCents
		}
		totals[o.Customer] += sum
	}
	return totals
}

// SummaryJSON returns {"orders":<number of orders>,"totals":{<customer>:<total>,...}}
// with the totals of TotalByCustomer, customers in alphabetical order.
func SummaryJSON(orders []Order) ([]byte, error) {
	summary := struct {
		Orders int            `json:"orders"`
		Totals map[string]int `json:"totals"`
	}{len(orders), TotalByCustomer(orders)}
	return json.Marshal(summary)
}
