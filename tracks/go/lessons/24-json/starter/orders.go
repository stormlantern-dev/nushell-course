package orders

// Item is one line of an order. In JSON: "sku", "qty", "price_cents".
type Item struct {
	SKU        string
	Qty        int
	PriceCents int
}

// Order is a customer's order. In JSON: "id", "customer", "items", and
// "note", which is left out when empty.
type Order struct {
	ID       string
	Customer string
	Items    []Item
	Note     string
}

// ParseOrders decodes a JSON array of orders. It returns an error for
// invalid JSON, for fields that Order and Item do not have, and for an
// order without an id.
func ParseOrders(data []byte) ([]Order, error) {
	return nil, nil
}

// TotalByCustomer returns, per customer, the sum of qty × price_cents
// over all their orders' items. Every customer with an order is in the
// map, also when their total is 0.
func TotalByCustomer(orders []Order) map[string]int {
	return nil
}

// SummaryJSON returns {"orders":<number of orders>,"totals":{<customer>:<total>,...}}
// with the totals of TotalByCustomer, customers in alphabetical order.
func SummaryJSON(orders []Order) ([]byte, error) {
	return nil, nil
}
