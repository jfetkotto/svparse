package driver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A class can name an interface by a virtual interface, and an interface a
// class, each with values made from its own (LRM 8.25, 25.9). These loops go
// through every kind of member that has a type or value, and end by a value,
// come back with the same values, or go on with new ones.

// loopElement is a class or an interface of a loop, with one member whose size,
// in bits, rests on a member of the next element.
type loopElement struct {
	kind string
	// iface is set for an interface.
	iface bool
	// decl declares the member with the size E+1, and base is what the class
	// extends; in a value they are the element's number.
	decl, base string
	// size is the size of the member of the class with the parameter list %s,
	// and handle that of the handle or virtual interface h of the element.
	size, handle string
	// modport is set to go through modport mp.
	modport bool
}

var loopElements = []loopElement{
	{kind: "variable", decl: "logic [E:0] m;", handle: "$bits(h.m)"},
	{kind: "static property", decl: "static logic [E:0] m;", size: "$bits(X#(%s)::m)"},
	{kind: "typedef", decl: "typedef logic [E:0] m;", size: "$bits(X#(%s)::m)"},
	{kind: "localparam", decl: "localparam int L = E + 1;", size: "X#(%s)::L"},
	{kind: "return type", decl: "static function logic [E:0] f(); return 0; endfunction", size: "$bits(X#(%s)::f())"},
	{kind: "method of a handle", decl: "function logic [E:0] f(); return 0; endfunction", handle: "$bits(h.f())"},
	{kind: "argument", decl: "static function int f(logic [E:0] a); return $bits(a); endfunction", size: "X#(%s)::f(0)"},
	{kind: "enum base", decl: "typedef enum logic [E:0] {EX} m;", size: "$bits(X#(%s)::m)"},
	{kind: "struct member", decl: "typedef struct packed { logic [E:0] a; } m;", size: "$bits(X#(%s)::m)"},
	{kind: "base class", base: "Bits#(E)", size: "$bits(X#(%s)::m)"},
	{kind: "type given to a class", decl: "static Type#(logic [E:0]) t;", size: "$bits(X#(%s)::t.v)"},
	{kind: "interface", iface: true, decl: "logic [E:0] m;", handle: "$bits(h.m)"},
	{kind: "interface parameter type", iface: true, decl: "localparam type T = logic [E:0]; T m;", handle: "$bits(h.m)"},
	{kind: "interface typedef", iface: true, decl: "typedef logic [E:0] t; t m;", handle: "$bits(h.m)"},
	{kind: "modport", iface: true, decl: "logic [E:0] m; modport mp(input m);", handle: "$bits(h.m)", modport: true},
	{kind: "modport expression", iface: true, decl: "logic [E:0] m; modport mp(input .p(m));", handle: "$bits(h.p)", modport: true},
}

const loopHelpers = "class Bits #(int n = 0); static logic [n:0] m; endclass class Type #(type T = int); T v; endclass "

// loop writes the elements, each naming the next, and the last the first. The
// size of the member of one with the parameter W is one more than that of the
// next with the parameter list next, and 2 if stop, which can name W, is true.
func loop(els []loopElement, next, stop string) (classes, interfaces []string) {
	name := func(i int) string { return fmt.Sprintf("X%d", i%len(els)) }
	for i := range els {
		if !els[i].iface {
			classes = append(classes, "typedef class "+name(i)+";")
		}
	}
	for i, el := range els {
		to := els[(i+1)%len(els)]
		var before, size string
		switch {
		case to.size != "":
			size = strings.ReplaceAll(fmt.Sprintf(to.size, next), "X#", name(i+1)+"#")
		default:
			before, size = "static "+name(i+1)+"#("+next+") h; ", to.handle
			if to.iface {
				before = "static " + viface(to, name(i+1), next) + " h; "
			}
			if el.iface {
				before = strings.TrimPrefix(before, "static ")
			}
		}
		if stop != "" {
			size = "((" + stop + ") ? 1 : " + size + ")"
		}
		if el.base != "" {
			if before != "" {
				// The base is named before the class declares anything.
				classes = append([]string{fmt.Sprintf("typedef class H%d;", i)}, classes...)
				classes = append(classes, fmt.Sprintf("class H%d #(int W = 1); %s endclass", i, before))
				size = strings.ReplaceAll(size, "(h.", fmt.Sprintf("(H%d#(W)::h.", i))
			}
			classes = append(classes, fmt.Sprintf("class %s #(int W = 1) extends %s; endclass", name(i), strings.Replace(el.base, "E", size, 1)))
			continue
		}
		body := before + strings.Replace(el.decl, "[E:0]", "["+size+":0]", 1)
		body = strings.Replace(body, "= E + 1", "= "+size+" + 1", 1)
		body = strings.ReplaceAll(body, "{EX}", fmt.Sprintf("{EX%d}", i))
		if el.iface {
			interfaces = append(interfaces, fmt.Sprintf("interface %s #(int W = 1); %s endinterface", name(i), body))
		} else {
			classes = append(classes, fmt.Sprintf("class %s #(int W = 1); %s endclass", name(i), body))
		}
	}
	return classes, interfaces
}

func viface(el loopElement, name, list string) string {
	s := "virtual " + name + "#(" + list + ")"
	if el.modport {
		s += ".mp"
	}
	return s
}

// use is a module that needs the size of the member of X0 #(3), and compares
// it with bits.
func use(el loopElement, bits int) string {
	before, size := "", strings.ReplaceAll(el.size, "X#(%s)", "X0#(3)")
	if el.size == "" {
		before, size = "X0#(3) h; ", el.handle
		if el.iface {
			before = viface(el, "X0", "3") + " h; "
		}
	}
	return fmt.Sprintf(`module top; %sif (%s != %d) $error("w"); endmodule`, before, size, bits)
}

func namesOf(els []loopElement) string {
	var out []string
	for _, el := range els {
		out = append(out, el.kind)
	}
	return strings.Join(out, ", ")
}

// loopsOfElements are the loops of one and of two elements, and some longer
// ones.
func loopsOfElements() (out [][]loopElement) {
	for i, a := range loopElements {
		out = append(out, []loopElement{a})
		for _, b := range loopElements[i:] {
			out = append(out, []loopElement{a, b})
			if a.kind != b.kind {
				out = append(out, []loopElement{b, a})
			}
		}
	}
	for i := range loopElements {
		at := func(k int) loopElement { return loopElements[(i+k)%len(loopElements)] }
		out = append(out, []loopElement{at(0), at(5), at(10)}, []loopElement{at(0), loopElements[11], at(3), loopElements[15], at(7)})
	}
	return out
}

// TestLoopsThroughClassesAndInterfaces checks each loop in several orders of
// its files and declarations, elaborated, and with everything asked of the
// Model first, which has no elaborated values then.
func TestLoopsThroughClassesAndInterfaces(t *testing.T) {
	stack := debug.SetMaxStack(recursionStack)
	t.Cleanup(func() { debug.SetMaxStack(stack) }) // once the parallel ones end
	circular := []string{" is defined in terms of itself", " depends on itself", " depends on "}
	// What has no value for want of the one that needs itself may be said to
	// have none as well.
	besides := []string{"is not known at compile time", "constant function calls nested more than"}
	endless := append(circular[:len(circular):len(circular)], "working out ")
	for k, els := range loopsOfElements() {
		if (testing.Short() || raceDetector) && k%13 != 0 {
			continue
		}
		t.Run(namesOf(els), func(t *testing.T) {
			t.Parallel()
			// What a typedef leads to through types and values written in
			// declarations is reported, even if a value ends it (see
			// feature/two-class-recursion-ended-by-a-value on the roadmap).
			typedefs := slices.ContainsFunc(els, func(el loopElement) bool { return !el.iface && strings.Contains(el.decl, "typedef") })
			for _, v := range []struct {
				name, next, stop string
				want             []string
			}{
				{"ends by a value", "W+1", "W >= 6", nil},
				{"same values", "W", "", circular},
				{"new values", "W+1", "", endless},
			} {
				classes, interfaces := loop(els, v.next, v.stop)
				module := use(els[0], 5)
				// The forward declarations stay in front.
				n := 0
				for n < len(classes) && strings.HasPrefix(classes[n], "typedef") {
					n++
				}
				first := strings.Join(classes[:n], " ") + " " + loopHelpers
				cs := strings.Join(classes[n:], " ") + " "
				slices.Reverse(classes[n:])
				backwards, is := strings.Join(classes[n:], " "), strings.Join(interfaces, " ")+" "
				for i, order := range [][]string{{first + cs + is + module}, {first + is + cs, module}, {first + backwards, module, is}} {
					for _, queryFirst := range []bool{false, true} {
						if raceDetector && (i != k%3 || queryFirst != (k/13%2 == 0)) {
							continue // another loop has it
						}
						src := order
						if v.want == nil {
							src = slices.Clone(order)
							for j := range src {
								src[j], _ = proven(src[j])
							}
						}
						got := specMessages(t, queryFirst, src...)
						if i == 0 && !queryFirst {
							if linted := lintMessages(t, src[0]); !slices.Equal(linted, got) {
								t.Errorf("%s:\n%s\nchecked %q\nlinted  %q", v.name, src[0], got, linted)
							}
						}
						ok := len(got) > 0
						switch {
						case v.want == nil && !typedefs:
							ok = slices.Equal(got, []string{"$warning: right 0 (20.10.1)"})
						case v.want == nil:
							ok = ok && !slices.ContainsFunc(got, func(s string) bool {
								return !strings.Contains(s, " of (6.18)") && !strings.HasSuffix(s, "is defined in terms of itself (6.18)") && !strings.Contains(s, "right")
							})
						default:
							has := func(s string, of []string) bool {
								return slices.ContainsFunc(of, func(w string) bool { return strings.Contains(s, w) })
							}
							ok = slices.ContainsFunc(got, func(s string) bool { return has(s, v.want) })
							for _, s := range got {
								ok = ok && (has(s, v.want) || has(s, besides))
							}
						}
						if !ok {
							t.Errorf("%s, order %d, queries first %v:\n%s\ngot %q", v.name, i, queryFirst, strings.Join(src, "\n"), got)
							return
						}
					}
				}
			}
		})
	}
}

// A virtual interface has the default type of a parameter it gives no value for
// (LRM 25.9). A port has the type of the instance connected to it, which the
// module alone does not tell (LRM 25.3), also behind a modport.
func TestDefaultTypesOfAnInterface(t *testing.T) {
	const types = `typedef struct packed { logic a; } one; typedef struct packed { logic a, w; } two;
interface bus #(int n = 9, type T = one); T v; logic [n:0] x; modport m(input v, x); endinterface `
	for _, port := range []string{"bus p", "bus.m p"} {
		src, want := proven(types + "module s(" + port + `); logic y; virtual bus k; virtual bus#(2) h; assign y = p.v.w; if ($bits(p.v) != 2 || $bits(p.x) != 5 || $bits(k.v) != 1 || $bits(h.v) != 1 || $bits(h.x) != 3) $error("w"); endmodule module top; bus #(4, two) i(); s s1(i); endmodule`)
		if got := specMessages(t, false, src); !slices.Equal(got, want) {
			t.Errorf("%s: got %q", port, got)
		}
		if got := lintMessages(t, src); !slices.Equal(got, want) {
			t.Errorf("%s: linted %q", port, got)
		}
	}
	if got := specMessages(t, false, types+"module top; virtual bus k; logic y; assign y = k.v.w; endmodule"); len(got) != 1 || !strings.Contains(got[0], `no member "w"`) {
		t.Errorf("got %q", got)
	}
}

// lintMessages is what specMessages is for src, from the lint command.
func lintMessages(t *testing.T, src string) (out []string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.sv")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Analyze(context.Background(), Options{Files: []string{path}, Elaborate: true, Lint: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range res.Diagnostics {
		if d.Severity != diag.Error && d.Code != diag.CodeElaborationTask {
			continue // a finding of a lint rule
		}
		if s := fmt.Sprintf("%s (%s)", d.Message, d.Clause); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}
