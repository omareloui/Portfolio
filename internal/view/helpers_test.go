package view

import (
	"slices"
	"testing"
)

func TestFillRow(t *testing.T) {
	spans := func(cs []rowCard) (d, md []int) {
		for _, c := range cs {
			if c.Shown {
				d, md = append(d, c.Span), append(md, c.SpanMd)
			}
		}
		return
	}
	cases := []struct {
		name  string
		in    []rowCard
		d, md []int
	}{
		{"all shown", []rowCard{{4, 6, true, false}, {4, 6, true, false}, {4, 12, true, false}}, []int{4, 4, 4}, []int{6, 6, 12}},
		{"resume hidden", []rowCard{{4, 6, true, false}, {4, 6, true, false}, {4, 12, false, false}}, []int{6, 6}, []int{6, 6}},
		{"clock hidden", []rowCard{{4, 6, true, false}, {4, 6, false, false}, {4, 12, true, false}}, []int{6, 6}, []int{12, 12}},
		{"lone survivor", []rowCard{{7, 12, false, false}, {5, 12, true, false}}, []int{12}, []int{12}},
		{"fixed keeps width", []rowCard{{5, 6, false, false}, {4, 6, true, false}, {3, 12, true, true}}, []int{9, 3}, []int{12, 12}},
		{"only fixed left", []rowCard{{5, 6, false, false}, {4, 6, false, false}, {3, 12, true, true}}, []int{12}, []int{12}},
	}
	for _, c := range cases {
		d, md := spans(fillRow(c.in...))
		if !slices.Equal(d, c.d) || !slices.Equal(md, c.md) {
			t.Errorf("%s: got %v / %v, want %v / %v", c.name, d, md, c.d, c.md)
		}
	}
}
