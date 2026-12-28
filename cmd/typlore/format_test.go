package main

import "testing"

func TestToolApply(t *testing.T) {
	bold, h1, list := tools[0][0], tools[1][0], tools[1][2]
	table := tools[3][1]
	cases := []struct {
		name       string
		t          tool
		src        string
		start, end int
		want       string
		ws, we     int
	}{
		{"bold selection", bold, "ciao mondo", 5, 10, "ciao *mondo*", 6, 11},
		{"bold caret", bold, "ciao ", 5, 5, "ciao **", 6, 6},
		{"bold unicode", bold, "è là", 2, 4, "è *là*", 3, 5},
		{"heading", h1, "uno\ndue", 5, 5, "uno\n= due", 7, 7},
		{"heading replaces list", h1, "- due", 3, 3, "= due", 3, 3},
		{"heading toggles off", h1, "= due", 4, 4, "due", 2, 2},
		{"list keeps indent", list, "a\n  + b\n  c", 3, 10, "a\n  - b\n  - c", 3, 12},
		{"table caret", table, "x", 1, 1, "x#table(\n  columns: 3,\n  [A], [B], [C],\n  [1], [2], [3],\n)", 26, 26},
	}
	for _, c := range cases {
		got, s, e := c.t.apply(c.src, c.start, c.end)
		if got != c.want || s != c.ws || e != c.we {
			t.Errorf("%s: got %q [%d,%d], want %q [%d,%d]", c.name, got, s, e, c.want, c.ws, c.we)
		}
	}
}
