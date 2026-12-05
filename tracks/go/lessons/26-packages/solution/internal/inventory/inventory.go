// Package inventory keeps stock counts of named items.
package inventory

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// ErrNotEnough is returned (wrapped) by Remove when there is not enough
// of an item in stock.
var ErrNotEnough = errors.New("not enough in stock")

// Inventory holds a count per item name. Use New to make one.
type Inventory struct {
	counts map[string]int
}

// New returns an empty inventory.
func New() *Inventory {
	return &Inventory{counts: make(map[string]int)}
}

// Add puts qty more of name in stock. A qty of 0 or less changes nothing.
func (inv *Inventory) Add(name string, qty int) {
	if qty > 0 {
		inv.counts[name] += qty
	}
}

// Remove takes qty of name out of stock. If fewer than qty are in stock
// (also for an item never added) it changes nothing and returns an error
// that wraps ErrNotEnough.
func (inv *Inventory) Remove(name string, qty int) error {
	have := inv.counts[name]
	if have < qty {
		return fmt.Errorf("remove %d %s: only %d in stock: %w", qty, name, have, ErrNotEnough)
	}
	if have == qty {
		delete(inv.counts, name)
	} else {
		inv.counts[name] = have - qty
	}
	return nil
}

// Count returns how many of name are in stock.
func (inv *Inventory) Count(name string) int {
	return inv.counts[name]
}

// Total returns the number of units in stock over all items.
func (inv *Inventory) Total() int {
	total := 0
	for _, n := range inv.counts {
		total += n
	}
	return total
}

// Items returns the names of the items in stock (count above 0), sorted.
func (inv *Inventory) Items() []string {
	return slices.Sorted(maps.Keys(inv.counts))
}
