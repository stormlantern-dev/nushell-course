package main

import (
	"fmt"

	"packages/internal/inventory"
)

func main() {
	inv := inventory.New()
	inv.Add("apple", 3)
	inv.Add("pear", 2)
	if err := inv.Remove("apple", 1); err != nil {
		fmt.Println("error:", err)
	}
	if err := inv.Remove("pear", 5); err != nil {
		fmt.Println("error:", err)
	}
	for _, name := range inv.Items() {
		fmt.Println(name, inv.Count(name))
	}
	fmt.Println("total:", inv.Total())
}
