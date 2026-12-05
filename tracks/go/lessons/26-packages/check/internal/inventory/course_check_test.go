package inventory

import (
	"errors"
	"slices"
	"testing"
)

func TestNew(t *testing.T) {
	inv := New()
	if inv == nil {
		t.Fatalf("New() = nil, want an empty inventory")
	}
	if got := inv.Total(); got != 0 {
		t.Errorf("New().Total() = %d, want 0", got)
	}
	if got := inv.Count("apple"); got != 0 {
		t.Errorf("New().Count(\"apple\") = %d, want 0", got)
	}
	if got := inv.Items(); len(got) != 0 {
		t.Errorf("New().Items() = %v, want []", got)
	}
}

func TestAdd(t *testing.T) {
	inv := New()
	inv.Add("pear", 2)
	inv.Add("apple", 3)
	inv.Add("apple", 4)
	inv.Add("plum", 0)
	inv.Add("fig", -2)
	for name, want := range map[string]int{"apple": 7, "pear": 2, "plum": 0, "fig": 0} {
		if got := inv.Count(name); got != want {
			t.Errorf("after Add pear 2, apple 3, apple 4, plum 0, fig -2: Count(%q) = %d, want %d", name, got, want)
		}
	}
	if got := inv.Total(); got != 9 {
		t.Errorf("after Add pear 2, apple 3, apple 4, plum 0, fig -2: Total() = %d, want 9", got)
	}
	if got, want := inv.Items(), []string{"apple", "pear"}; !slices.Equal(got, want) {
		t.Errorf("after Add pear 2, apple 3, apple 4, plum 0, fig -2: Items() = %v, want %v", got, want)
	}
}

func TestRemove(t *testing.T) {
	cases := []struct {
		name      string
		qty       int
		wantErr   bool
		wantCount int
	}{
		{"apple", 1, false, 4},
		{"apple", 5, false, 0},
		{"apple", 6, true, 5},
		{"pear", 2, false, 0},
		{"pear", 3, true, 2},
		{"kiwi", 1, true, 0},
	}
	for _, tc := range cases {
		inv := New()
		inv.Add("apple", 5)
		inv.Add("pear", 2)
		err := inv.Remove(tc.name, tc.qty)
		if tc.wantErr && !errors.Is(err, ErrNotEnough) {
			t.Errorf("with 5 apple, 2 pear: Remove(%q, %d) = %v, want an error wrapping ErrNotEnough", tc.name, tc.qty, err)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("with 5 apple, 2 pear: Remove(%q, %d) = %v, want <nil>", tc.name, tc.qty, err)
		}
		if got := inv.Count(tc.name); got != tc.wantCount {
			t.Errorf("with 5 apple, 2 pear, after Remove(%q, %d): Count(%q) = %d, want %d", tc.name, tc.qty, tc.name, got, tc.wantCount)
		}
	}
}

func TestItemsAfterRemove(t *testing.T) {
	inv := New()
	inv.Add("cherry", 1)
	inv.Add("banana", 2)
	inv.Add("apple", 3)
	if err := inv.Remove("banana", 2); err != nil {
		t.Fatalf("Remove(\"banana\", 2) with 2 in stock = %v, want <nil>", err)
	}
	if got, want := inv.Items(), []string{"apple", "cherry"}; !slices.Equal(got, want) {
		t.Errorf("after removing all bananas: Items() = %v, want %v", got, want)
	}
	if got := inv.Total(); got != 4 {
		t.Errorf("after removing all bananas: Total() = %d, want 4", got)
	}
}
