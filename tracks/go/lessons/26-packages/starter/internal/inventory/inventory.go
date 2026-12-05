// Package inventory keeps stock counts of named items.
package inventory

import "errors"

// ErrNotEnough is returned (wrapped) by Remove when there is not enough
// of an item in stock.
var ErrNotEnough = errors.New("not enough in stock")

// Inventory holds a count per item name. Use New to make one.
type Inventory struct {
	// Add an unexported field for the counts.
}

// New returns an empty inventory.
func New() *Inventory {
	return &Inventory{}
}

// Add puts qty more of name in stock. A qty of 0 or less changes nothing.
func (inv *Inventory) Add(name string, qty int) {
}

// Remove takes qty of name out of stock. If fewer than qty are in stock
// (also for an item never added) it changes nothing and returns an error
// that wraps ErrNotEnough.
func (inv *Inventory) Remove(name string, qty int) error {
	return nil
}

// Count returns how many of name are in stock.
func (inv *Inventory) Count(name string) int {
	return 0
}

// Total returns the number of units in stock over all items.
func (inv *Inventory) Total() int {
	return 0
}

// Items returns the names of the items in stock (count above 0), sorted.
func (inv *Inventory) Items() []string {
	return nil
}
