package driver

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// What is wrong in the body of a class with parameters depends on the values a
// specialization gives them (LRM 8.25), and is reported once for the line, as
// one specialization has it, whatever order they are named or read in.
func TestFindingsInBodiesOfSpecializations(t *testing.T) {
	const bus = "interface bus #(int W = 8); logic [W-1:0] d; endinterface\n"
	n := 500
	if raceDetector {
		n = 50
	}
	many := func(format string) (out []string) {
		for i := range n {
			out = append(out, strings.ReplaceAll(format, "%", strconv.Itoa(i+1)))
		}
		return out
	}
	for _, tc := range []struct {
		name string
		// classes and the module's declarations each come in both orders.
		classes, decls []string
		want           []string // what is said, without where
	}{
		{"virtual interface by default and written out",
			[]string{bus, "class drv #(int W = 8, type VIF = virtual bus#(W)); VIF vif; virtual bus#(W) v2; function void f(); v2 = vif; vif = v2; endfunction endclass\n"},
			[]string{"drv#(4) d;", "drv#(4, virtual bus#(5)) e;"},
			[]string{"cannot assign virtual bus to virtual bus: its W is 4, not 5 (25.9)", "cannot assign virtual bus to virtual bus: its W is 5, not 4 (25.9)"}},
		{"virtual interface written out twice",
			[]string{bus, "class drv #(int W = 8, type VIF = virtual bus#(W)); VIF vif; virtual bus#(W) v2; function void f(); v2 = vif; endfunction endclass\n"},
			[]string{"drv#(4, virtual bus#(4)) d;", "drv#(4, virtual bus#(5)) e;"},
			[]string{"cannot assign virtual bus to virtual bus: its W is 5, not 4 (25.9)"}},
		{"virtual interface in a class argument",
			[]string{bus, "class A #(type V = int); V v; endclass\n", "class B #(type T = int); T a; virtual bus#(4) w; function void f(); w = g(a); endfunction static function virtual bus#(4) g(T x); byte q[$]; q = x.v.d; return null; endfunction endclass\n"},
			[]string{"B#(A#(virtual bus#(4))) d;", "B#(A#(virtual bus#(6))) e;"},
			[]string{"cannot assign logic [3:0] to byte [$] (7.6)"}},
		{"virtual interface in a queue of structs",
			[]string{bus, "class B #(type T = int); T a; typedef enum logic [3:0] {X = $bits(a.v.d), Y = 4} e; e x; endclass\n", "class H #(type V = int); typedef struct { V v; } s; B#(s) b; endclass\n"},
			[]string{"H#(virtual bus#(3)) d;", "H#(virtual bus#(4)) e;"},
			[]string{`enum member "Y" has the same value 4 as "X" (6.19)`}},
		{"virtual interface given to a module, for each instance",
			[]string{bus, "module s #(type V = int); V v; virtual bus#(5) w; initial w = v; endmodule\n"},
			[]string{"s#(virtual bus#(4)) a();", "s#(virtual bus#(5)) b();", "s#(virtual bus#(6)) c();"},
			[]string{"cannot assign virtual bus to virtual bus: its W is 4, not 5 (25.9)", "cannot assign virtual bus to virtual bus: its W is 6, not 5 (25.9)"}},
		{"enum values of another class",
			[]string{"class A #(int n = 1); localparam int V = n; endclass\n", "class B #(int n = 1); typedef enum {P1 = A#(n)::V, R1 = 1} e; e x; endclass\n"},
			[]string{"B b;", "B#(2) c;"},
			[]string{`enum member "R1" has the same value 1 as "P1" (6.19)`}},
		{"enum values apart in what is named",
			[]string{"class A #(int n = 1); localparam int V = n; endclass\n", "class B #(int n = 1); typedef enum {P1 = A#(n)::V, R1 = 1} e; e x; typedef enum {P2 = n, R2 = 1} f; f y; endclass\n"},
			[]string{"B#(3) b;", "B#(2) c;"}, nil},
		{"enum values of the class",
			[]string{"class C #(int n = 5); typedef enum {P1 = n, R1 = 1} e; e x; endclass\n"},
			[]string{"C#(1) b;", "C#(2) c;"},
			[]string{`enum member "R1" has the same value 1 as "P1" (6.19)`}},
		{"enum values that are inherited, or counted on",
			[]string{"class B #(int n = 3); localparam int K = n; class I; enum {P1 = K, R1 = 4} x; endclass endclass\n", "class D #(int n = 3) extends B#(n+1); enum {P2 = K, R2, S2 = 5} x; I i; endclass\n"},
			[]string{"D#(3) b;", "D#(7) c;"},
			[]string{`enum member "R1" has the same value 4 as "P1" (6.19)`, `enum member "S2" has the same value 5 as "R2" (6.19)`}},
		{"enum values that rest on nothing",
			[]string{"class C #(int n = 5); typedef enum {P1 = 1, R1 = 1, Q1 = n} e; e x; endclass\n"},
			[]string{"C#(1) b;", "C#(2) c;"},
			[]string{`enum member "Q1" has the same value 1 as "R1" (6.19)`, `enum member "R1" has the same value 1 as "P1" (6.19)`}},
		{"class that names itself without end",
			[]string{"class Node #(type T = int, int d = 3); Node#(T, d) next; Node#(T, d-1) c; function void g(); c = next; endfunction endclass\n"},
			[]string{"Node#(byte, 4) n;"},
			[]string{"cannot assign Node#(T=byte,d=32'sh00000004) to Node#(T=byte,d=32'sh00000003) (8.14)"}},
		{"many widths",
			[]string{"class C #(int w = 1); logic [w-1:0] a; byte q[$]; function void g(); q = a; endfunction endclass\n"},
			many("C#(%) c%;"),
			[]string{"cannot assign logic [0:0] to byte [$] (7.6)"}},
		{"many types",
			[]string{"class C #(type T = int); T a; byte q[$]; function void g(); q = a; endfunction endclass\n"},
			many("C#(logic [%:0]) c%;"),
			[]string{"cannot assign logic [1:0] to byte [$] (7.6)"}},
		{"two things wrong at one place",
			[]string{"class C #(int n = 1); typedef enum bit [1:0] {A = 1, B = n} e; e x; endclass\n"},
			many("C#(%) c%;"),
			[]string{`enum member "B" has the same value 1 as "A" (6.19)`, `the value of enum member "B" does not fit the base type, which holds 0 to 3 (6.19)`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel() // the race detector makes these slow
			back := func(s []string) []string {
				s = slices.Clone(s)
				slices.Reverse(s)
				return s
			}
			// Each in a package, which may be in a file after its use.
			var classes []string
			imports := ""
			for i, src := range tc.classes {
				if strings.HasPrefix(src, "class") {
					src = fmt.Sprintf("package p%d; %s%s endpackage\n", i, imports, strings.TrimSpace(src))
					imports += fmt.Sprintf("import p%d::*; ", i)
				}
				classes = append(classes, src)
			}
			for i, decls := range [][]string{tc.decls, back(tc.decls)} {
				module := "module m; " + imports + strings.Join(decls, " ") + " endmodule\n"
				files := append(slices.Clone(classes), module)
				for j, files := range [][]string{files, back(files), {strings.Join(files, "")}} {
					for _, queryFirst := range []bool{false, true} {
						if raceDetector && queryFirst != ((i+j)%2 == 0) {
							continue // the other order of the declarations has it
						}
						_, got := throughMessages(t, queryFirst, files...)
						for i, s := range got {
							_, got[i], _ = strings.Cut(s, ": ")
						}
						slices.Sort(got)
						if !slices.Equal(got, tc.want) {
							t.Fatalf("queries first %v: %.300q\ngot  %.600q\nwant %q", queryFirst, files, got, tc.want)
						}
					}
				}
			}
		})
	}
}
