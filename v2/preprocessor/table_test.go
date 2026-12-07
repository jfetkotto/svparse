package preprocessor

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func checkBalance(t *testing.T, m *macroTable) {
	t.Helper()
	if m == nil {
		return
	}
	if d := m.left.size() - m.right.size(); d < -1 || d > 1 || m.height != 1+max(m.left.size(), m.right.size()) {
		t.Fatalf("unbalanced at %s: %d and %d under %d", m.name, m.left.size(), m.right.size(), m.height)
	}
	checkBalance(t, m.left)
	checkBalance(t, m.right)
}

// The table behaves as a map would, keeps its old versions, and Changed finds
// exactly the differences between any two of them.
func TestMacroTableAgainstMap(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	type version struct {
		t *macroTable
		m map[string]*macroDef
	}
	versions := []version{{nil, map[string]*macroDef{}}}
	for range 3000 {
		from := versions[r.IntN(len(versions))]
		tab, m := from.t, map[string]*macroDef{}
		for k, v := range from.m {
			m[k] = v
		}
		for range 1 + r.IntN(4) {
			name := fmt.Sprintf("m%02d", r.IntN(60))
			if r.IntN(3) == 0 {
				tab = tab.delete(name)
				delete(m, name)
				continue
			}
			def := &macroDef{name: name, defFile: fmt.Sprint(r.IntN(3))}
			tab = tab.set(name, def)
			if old, ok := m[name]; !ok || !old.same(def) {
				m[name] = def
			}
		}
		checkBalance(t, tab)
		versions = append(versions, version{tab, m})

		other := versions[r.IntN(len(versions))]
		for _, v := range []version{from, {tab, m}, other} {
			n := 0
			v.t.each(func(name string, def *macroDef) {
				n++
				if v.m[name] != def {
					t.Fatalf("%s: %v, want %v", name, def, v.m[name])
				}
			})
			if n != len(v.m) {
				t.Fatalf("%d entries, want %d", n, len(v.m))
			}
		}
		var want []string
		for k, v := range m {
			if o, ok := other.m[k]; !ok || !o.same(v) {
				want = append(want, k)
			}
		}
		for k := range other.m {
			if _, ok := m[k]; !ok {
				want = append(want, k)
			}
		}
		slices.Sort(want)
		got := (&Macros{root: tab}).Changed(&Macros{root: other.t})
		if !slices.Equal(got, want) {
			t.Fatalf("Changed = %v, want %v", got, want)
		}
	}
}

func run(path, src string, opts Options) Result {
	return PreprocessDetailed(path, src, nil, opts)
}

// A file that defines nothing new hands back the very set it started from.
func TestMacrosUnchangedAreTheSameSet(t *testing.T) {
	first := run("a.sv", "`define A 1\n`define F(x, y=2) x+y\n", Options{}).Macros
	for _, src := range []string{"module m; endmodule\n", "`undef NONE\n", "`ifdef A\n`endif\n"} {
		if got := run("b.sv", src, Options{Macros: first}).Macros; got != first {
			t.Errorf("%q: a new set", src)
		}
	}
	if got := run("a.sv", "`define A 1\n`define F(x, y=2) x+y\n", Options{Macros: first}).Macros; got != first {
		t.Errorf("defining the same again: a new set, changed %v", got.Changed(first))
	}
	second := run("b.sv", "`undef A\n`define B\n", Options{Macros: first}).Macros
	if got := second.Changed(first); !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("changed %v", got)
	}
	// The first set is as it was.
	if res := run("c.sv", "`A\n", Options{Macros: first}); len(res.Errors) != 0 || res.Tokens[0].Text != "1" {
		t.Errorf("first set was changed: %+v", res)
	}
}

// References are the names whose definitions a file's reading depended on,
// defined or not.
func TestMacroReferences(t *testing.T) {
	src := "`define LOCAL 1\n`ifdef GUARD\n`else\n`endif\n`ifndef OTHER\n`elsif THIRD\n`endif\n`USED `LOCAL\n`undef GONE\n`ifdef FALSE\n`SKIPPED\n`endif\n"
	res := run("a.sv", src, Options{RecordReferences: true})
	want := "FALSE GUARD LOCAL OTHER USED"
	if got := strings.Join(res.References, " "); got != want {
		t.Errorf("references %q, want %q", got, want)
	}
	if got := strings.Join(res.Written, " "); got != "GONE LOCAL" || res.Cleared {
		t.Errorf("written %q, cleared %v", got, res.Cleared)
	}
	if got := run("a.sv", src, Options{}); got.References != nil || got.Written != nil {
		t.Errorf("not asked for: %v %v", got.References, got.Written)
	}
	if !run("a.sv", "`undefineall\n", Options{RecordReferences: true}).Cleared {
		t.Error("`undefineall: not cleared")
	}
}

func TestMacrosWithoutFile(t *testing.T) {
	all := run("h.svh", "`define H_SVH\n`define FROM_H 1\n", Options{}).Macros
	all = run("a.sv", "`define FROM_A 2\n", Options{Macros: all}).Macros
	less := all.WithoutFile("h.svh")
	if got := less.Changed(all); !slices.Equal(got, []string{"FROM_H", "H_SVH"}) {
		t.Errorf("removed %v", got)
	}
	if all.WithoutFile("none.sv") != all {
		t.Error("nothing removed should give the same set")
	}
	var none *Macros
	if none.WithoutFile("a") != nil || len(none.Changed(nil)) != 0 {
		t.Error("nil is empty")
	}
}

// Starting a file must not cost the size of the table it starts from.
func BenchmarkStartFromManyMacros(b *testing.B) {
	for _, n := range []int{100, 50000} {
		var s strings.Builder
		for i := range n {
			fmt.Fprintf(&s, "`define MACRO_NAME_NUMBER_%d (%d + 1)\n", i, i)
		}
		m := run("d.sv", s.String(), Options{}).Macros
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				run("m.sv", "module m;\n  logic a;\nendmodule\n", Options{Macros: m})
			}
		})
	}
}

func TestMacrosUpdateAndDiffer(t *testing.T) {
	a := run("a.sv", "`define A 1\n`define B 2\n`define C 3\n", Options{}).Macros
	b := run("b.sv", "`define A 9\n`undef B\n`define D 4\n", Options{Macros: a}).Macros
	names := []string{"A", "B", "C", "D", "E"}
	if got := b.Differ(a, names); !slices.Equal(got, []string{"A", "B", "D"}) {
		t.Errorf("differ %v", got)
	}
	got := a.Update(b, []string{"A", "B"})
	if diff := got.Changed(a); !slices.Equal(diff, []string{"A", "B"}) {
		t.Errorf("updated names %v", diff)
	}
	if diff := got.Changed(b); !slices.Equal(diff, []string{"D"}) {
		t.Errorf("left %v", diff)
	}
	if a.Update(b, []string{"C", "E"}) != a {
		t.Error("an update that changes nothing should give the same set")
	}
}
