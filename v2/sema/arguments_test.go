package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// argumentErrors is the argument-count diagnostics CheckNames gives for src.
func argumentErrors(t *testing.T, src string) []string {
	t.Helper()
	var out []string
	for _, d := range checkNames(t, src) {
		if d.Code == diag.CodeArgumentCount {
			out = append(out, d.Message)
		}
	}
	return out
}

const argumentSubs = `
  function int add(int a, int b); return a + b; endfunction
  task automatic hello(input int n, input string s = "x"); endtask
  function int one(int a = 1, int b = 2); return a + b; endfunction
  function int legacy; input int a; input int b; return a + b; endfunction
`

// TestCallArgumentCount covers LRM 13.5.1: a call needs a value for every
// formal without a default and no more than the formals.
func TestCallArgumentCount(t *testing.T) {
	for _, tc := range []struct{ name, call, want string }{
		{"too few", "r = add(1);", `leaves argument b`},
		{"too many", "r = add(1, 2, 3);", `takes 2 arguments, 3 given`},
		{"task too few", "hello();", `leaves argument n`},
		{"task too many", `hello(1, "a", 2);`, `takes 2 arguments, 3 given`},
		{"unknown name", "r = add(.a(1), .c(2));", `no argument "c"`},
		{"twice", "r = add(.a(1), .a(2), .b(3));", `"a" of "add" is given more than once`},
		{"positional after named", "r = add(.a(1), 2);", `follows a named one`},
		{"named missing", "r = add(.a(1));", `leaves argument b`},
		{"omitted slot without default", "r = add(1, );", `leaves argument b`},
		{"non-ANSI too many", "r = legacy(1, 2, 3);", `takes 2 arguments`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "module m;" + argumentSubs + "initial begin int r; " + tc.call + " end endmodule"
			got := argumentErrors(t, src)
			if len(got) != 1 || !strings.Contains(got[0], tc.want) {
				t.Errorf("got %q, want one error containing %q", got, tc.want)
			}
		})
	}
}

// TestCallArgumentCountAccepted covers calls LRM 13.5 allows.
func TestCallArgumentCountAccepted(t *testing.T) {
	for _, call := range []string{
		"r = add(1, 2);",
		"r = add(.b(2), .a(1));",
		"r = add(add(1, 2), 3);",
		"r = add({1'b0, 1'b1}, 3);",
		`hello(1);`,
		`hello(.n(1), .s("y"));`,
		"r = one();",
		"r = one(, 5);",
		"r = one(.b(3));",
		"r = one(.a());",
		"r = legacy(1, 2);",
		"r = $clog2(8);",
	} {
		t.Run(call, func(t *testing.T) {
			src := "module m;" + argumentSubs + "initial begin int r; " + call + " end endmodule"
			if got := argumentErrors(t, src); len(got) != 0 {
				t.Errorf("unexpected: %q", got)
			}
		})
	}
}

// TestMethodArgumentCount checks calls of class methods and of a function
// declared outside its class body.
func TestMethodArgumentCount(t *testing.T) {
	src := `
class c;
  function int f(int a, int b = 1); return a; endfunction
  extern function int g(int a);
endclass
function int c::g(int a); return a; endfunction
module m;
  c o = new;
  initial begin int r; r = o.f(1); r = o.f(); r = o.g(1, 2); r = o.g(1); end
endmodule`
	got := argumentErrors(t, src)
	if len(got) != 2 {
		t.Fatalf("got %q, want errors for o.f() and o.g(1, 2)", got)
	}
}

// TestUnresolvedCallIsSilent reports no argument count for a callee that is
// not declared (the undeclared name is reported instead).
func TestUnresolvedCallIsSilent(t *testing.T) {
	if got := argumentErrors(t, "module m; initial nosuch(1, 2); endmodule"); len(got) != 0 {
		t.Errorf("unexpected: %q", got)
	}
}

// TestOutOfBlockReturnVariable assigns to a method's name inside its
// out-of-block body, where the name is the return variable (LRM 13.4.1,
// 8.24); in another method's body the name is still a call that needs
// arguments. A method of the same name in another class does not count.
func TestOutOfBlockReturnVariable(t *testing.T) {
	src := `package p;
  class c;
    extern function int f(int n);
    extern function int g(int n);
    extern static function int h(int n);
  endclass
  class d;
    extern function int f(int n);
  endclass
  function int c::f(int n);
    f = n;
    if (n > 0) f += 1;
  endfunction
  function int c::g(int n);
    int k = f;
    return k;
  endfunction
  function int c::h(int n);
    h = n;
  endfunction
  function int d::f(int n);
    begin f = n; end
  endfunction
endpackage`
	got := argumentErrors(t, src)
	if len(got) != 1 || !strings.Contains(got[0], `"f"`) {
		t.Errorf("got %q, want one error, for f inside c::g", got)
	}
}
