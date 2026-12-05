package closures

import "testing"

func TestCounter(t *testing.T) {
	a := Counter()
	for want := 1; want <= 3; want++ {
		if got := a(); got != want {
			t.Errorf("a := Counter(); call %d of a() = %d, want %d", want, got, want)
		}
	}
	b := Counter()
	if got := b(); got != 1 {
		t.Errorf("b := Counter() after three calls of a: b() = %d, want 1 (each counter has its own count)", got)
	}
	if got := a(); got != 4 {
		t.Errorf("a() after a fresh b := Counter() = %d, want 4", got)
	}
}

func TestMemoize(t *testing.T) {
	calls := map[int]int{}
	square := func(x int) int {
		calls[x]++
		return x * x
	}
	m := Memoize(square)
	for _, x := range []int{3, 3, 4, 3, -2, 4, 0, 0} {
		if got := m(x); got != x*x {
			t.Errorf("Memoize(square)(%d) = %d, want %d", x, got, x*x)
		}
	}
	for _, x := range []int{3, 4, -2, 0} {
		if calls[x] != 1 {
			t.Errorf("after m(%d) several times, square(%d) was called %d times, want 1", x, x, calls[x])
		}
	}

	// A second memoized function has its own cache.
	n := Memoize(func(x int) int { return x + 100 })
	if got := n(3); got != 103 {
		t.Errorf("Memoize(add100)(3) = %d, want 103 (another Memoize must not share the cache)", got)
	}
}

func TestCompose(t *testing.T) {
	double := func(x int) int { return x * 2 }
	inc := func(x int) int { return x + 1 }
	cases := []struct {
		desc string
		f    IntFunc
		x    int
		want int
	}{
		{"Compose(double, inc)", Compose(double, inc), 5, 12},
		{"Compose(inc, double)", Compose(inc, double), 5, 11},
		{"Compose(double, double)", Compose(double, double), 3, 12},
		{"Compose(inc, Compose(inc, inc))", Compose(inc, Compose(inc, inc)), 0, 3},
	}
	for _, tc := range cases {
		if got := tc.f(tc.x); got != tc.want {
			t.Errorf("%s(%d) = %d, want %d", tc.desc, tc.x, got, tc.want)
		}
	}
}

func TestMultipliers(t *testing.T) {
	fs := Multipliers(4)
	if len(fs) != 4 {
		t.Fatalf("len(Multipliers(4)) = %d, want 4", len(fs))
	}
	for i, f := range fs {
		if got := f(10); got != i*10 {
			t.Errorf("Multipliers(4)[%d](10) = %d, want %d", i, got, i*10)
		}
	}
	if got := Multipliers(0); len(got) != 0 {
		t.Errorf("len(Multipliers(0)) = %d, want 0", len(got))
	}
}
