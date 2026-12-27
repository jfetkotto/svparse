package elab

import (
	"fmt"
	"slices"
	"testing"
)

// What does not rest on the parameter is reported where it is written, without
// elaboration and in a module that nothing instantiates, though something next
// to it rests on one; and what is right for the instance is not reported.
func TestErrorsBesideAParameter(t *testing.T) {
	for _, c := range []struct {
		code string
		stat []string // said where it is written
		inst []string // said besides for an instance with N = 3
		// The defaults to try: with others an error that rests on the
		// parameter hides the one that does not. All if nil.
		defaults []int
	}{
		// The number of elements is fixed, their width is not.
		{"logic [N-1:0] e [2] = '{1, 1, 1};", []string{"10.9"}, nil, nil},
		{"logic [1:0] e [N] = '{1, 1, 1};", nil, nil, nil},
		{"class c; endclass c h; logic [N-1:0] e [2]; initial e = '{h, 1};", []string{"8.14"}, nil, nil},
		{"class c; endclass c h; int e [N]; initial e = '{1, h, 1};", []string{"8.14"}, nil, []int{3, 6}},
		{"class c; endclass c h; int e [N]; initial e = '{1, h};", []string{"8.14"}, []string{"10.9"}, []int{2, 3, 6}},
		{"class c; endclass c h; int e [2]; initial e = '{N{h}};", []string{"8.14"}, []string{"10.9"}, []int{1, 2}},
		{"int e [N] = '{1: 0, 1: 1, default: 0};", []string{"10.9.1"}, nil, []int{2, 3, 6}},
		{"struct {logic [N-1:0] a; int b;} e = '{a: 1, c: 2, default: 0};", []string{"10.9"}, nil, nil},
		{"struct {logic [N-1:0] a; int b;} e = '{1, 2, 3};", []string{"10.9"}, nil, nil},
		{"typedef logic [2:0] t; struct {logic [N-1:0] a; int b;} e = '{t: 1, int: 2};", nil, nil, nil},
		{"int e [N][2] = '{'{1, 1}, '{1, 1, 1}, '{1, 1}};", []string{"10.9"}, nil, []int{3, 6}},
		// Two of three members differ whatever N is.
		{"union packed {logic [N-1:0] a; logic [4:0] b; logic [5:0] c;} e;", []string{"7.3.1"}, nil, nil},
		{"union packed {logic [4:0] b; logic [N-1:0] a; logic [5:0] c;} e;", []string{"7.3.1"}, nil, nil},
		{"union packed {logic [N-1:0] a; int b [2];} e;", []string{"7.2.1"}, nil, nil},
		{"union packed {logic [N-1:0] a; real b;} e;", []string{"7.2.1"}, nil, nil},
		{"logic [7:0] e; int a; logic [N-1:0] b; initial e = {>>{a, b}};", []string{"11.4.14.3"}, nil, nil},
		{"wire [N-1:0] a; wire [1:0] b; wire [2:0] c; alias b = c;", []string{"10.11"}, nil, nil},
	} {
		if c.defaults == nil {
			c.defaults = []int{1, 2, 3, 6}
		}
		for _, d := range c.defaults {
			for _, top := range []string{"", "s #(3) u();"} {
				src := fmt.Sprintf("module s #(int N = %d); %s endmodule module m; %s endmodule", d, c.code, top)
				for _, statically := range []bool{true, false} {
					want := slices.Clone(c.stat)
					if !statically && top != "" {
						want = append(want, c.inst...)
					}
					var got []string
					ds := judged(t, src, statically)
					for _, d := range ds {
						got = append(got, d.Clause)
					}
					slices.Sort(want)
					slices.Sort(got)
					if !slices.Equal(got, want) {
						t.Errorf("statically %v: want %v, got %v\n%s", statically, want, ds, src)
					}
				}
			}
		}
	}
}
