package model

import "testing"

func TestRect(t *testing.T) {
	cases := []struct {
		r           Rect
		area, perim float64
	}{
		{Rect{3, 4}, 12, 14},
		{Rect{Width: 2.5, Height: 2}, 5, 9},
		{Rect{}, 0, 0},
	}
	for _, tc := range cases {
		r := tc.r
		if got := r.Area(); got != tc.area {
			t.Errorf("%+v.Area() = %v, want %v", tc.r, got, tc.area)
		}
		if got := r.Perimeter(); got != tc.perim {
			t.Errorf("%+v.Perimeter() = %v, want %v", tc.r, got, tc.perim)
		}
	}
}

func TestScale(t *testing.T) {
	cases := []struct {
		r    Rect
		f    float64
		want Rect
	}{
		{Rect{3, 4}, 2, Rect{6, 8}},
		{Rect{10, 6}, 0.5, Rect{5, 3}},
		{Rect{1, 1}, 1, Rect{1, 1}},
	}
	for _, tc := range cases {
		r := tc.r
		r.Scale(tc.f)
		if r != tc.want {
			t.Errorf("after %+v.Scale(%v) the rect is %+v, want %+v", tc.r, tc.f, r, tc.want)
		}
	}
}

func TestAccount(t *testing.T) {
	a := NewAccount("Ada")
	if a == nil {
		t.Fatal(`NewAccount("Ada") = nil, want an account`)
	}
	if got := a.Owner(); got != "Ada" {
		t.Errorf(`NewAccount("Ada").Owner() = %q, want "Ada"`, got)
	}
	if got := a.Balance(); got != 0 {
		t.Errorf(`NewAccount("Ada").Balance() = %d, want 0`, got)
	}
	if b := NewAccount("Ken"); b.Owner() != "Ken" {
		t.Errorf(`NewAccount("Ken").Owner() = %q, want "Ken"`, b.Owner())
	}

	steps := []struct {
		op      string
		amount  int
		wantErr bool
		balance int
	}{
		{"Deposit", 100, false, 100},
		{"Withdraw", 30, false, 70},
		{"Withdraw", 100, true, 70},
		{"Deposit", 0, true, 70},
		{"Deposit", -5, true, 70},
		{"Withdraw", 0, true, 70},
		{"Withdraw", -10, true, 70},
		{"Deposit", 5, false, 75},
		{"Withdraw", 75, false, 0},
		{"Withdraw", 1, true, 0},
	}
	for _, s := range steps {
		var err error
		if s.op == "Deposit" {
			err = a.Deposit(s.amount)
		} else {
			err = a.Withdraw(s.amount)
		}
		switch {
		case s.wantErr && err == nil:
			t.Errorf("%s(%d) = nil, want an error", s.op, s.amount)
		case !s.wantErr && err != nil:
			t.Errorf("%s(%d) = %v, want nil", s.op, s.amount, err)
		}
		if got := a.Balance(); got != s.balance {
			t.Errorf("after %s(%d), Balance() = %d, want %d", s.op, s.amount, got, s.balance)
			return
		}
	}
}
