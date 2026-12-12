package driver

import (
	"slices"
	"strings"
	"testing"
)

// A package shall not refer to items of the compilation unit (LRM 26.2): types,
// classes, parameters, functions and variables, also from a class or function
// inside it. Its own items, another package's and the built-in classes are
// fine, and so is a module naming the unit's items. The names are slang's.
func TestPackageRefersToTheUnit(t *testing.T) {
	src := `typedef enum {A, B} e_t;
class k; endclass
localparam int UP = 3;
function automatic int uf(); return 1; endfunction
typedef struct packed { logic a; } s_t;
s_t us;
package q; localparam int QP = 1; endpackage
package p;
  import q::*;
  k o;
  typedef k kt;
  class pk extends k; function int f(); return UP; endfunction endclass
  int x = UP + uf();
  e_t e;
  logic b = us.a;
  mailbox mb;
  int own = QP;
  int y = own + q::QP;
endpackage
module top; k ok; int z = UP; s_t m = us; endmodule
`
	var got []string
	for _, l := range checkSource(t, src) {
		if _, rest, ok := strings.Cut(l, " of the compilation unit"); ok && rest == " (LRM 26.2)" {
			_, name, _ := strings.Cut(l, "refers to ")
			got = append(got, strings.TrimSuffix(name, " of the compilation unit (LRM 26.2)"))
		}
	}
	want := []string{`"k"`, `"k"`, `"k"`, `"UP"`, `"UP"`, `"uf"`, `"e_t"`, `"us"`}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
