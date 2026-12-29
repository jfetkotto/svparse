package sema

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
)

// overlap reports whether two writes of parts, with paths p and q, may write the
// same bits: what conflictsOf has to find without comparing each with each. An
// index that is not known is taken not to overlap.
func overlap(p, q []step) bool {
	for i := 0; i < len(p) && i < len(q); i++ {
		a, b := p[i], q[i]
		switch {
		case a.end || b.end:
			return true
		case a.unknown || b.unknown:
			return false
		case a.member != "" || b.member != "":
			if a.member != b.member {
				return false
			}
		default:
			meet := false
			for _, x := range a.spans {
				for _, y := range b.spans {
					meet = meet || x.lo <= y.hi && y.lo <= x.hi
				}
			}
			if !meet {
				return false
			}
		}
	}
	return true
}

// refConflicts is conflictsOf by comparing every pair of writes: each that
// conflicts with an earlier one, unless an earlier write of the same process
// covers the same extent, with the earliest. Writes are keyed by position, which is
// unique here.
func refConflicts(ws []placedWrite) map[ast.Position]ast.Position {
	out := map[ast.Position]ast.Position{}
	for i := range ws {
		w := &ws[i]
		repeat, found := false, false
		var best ast.Position
		for j := range ws {
			o := &ws[j]
			if !before(o.at, w.at) {
				continue
			}
			if o.process() == w.process() {
				repeat = repeat || extentKey(o) == extentKey(w)
				continue
			}
			unknown := func(x *placedWrite) bool { return !x.whole && len(x.path) == 0 }
			all := func(x *placedWrite) bool { return x.whole || len(x.path) > 0 && x.path[0].end }
			if !w.exclusive() && !o.exclusive() || unknown(w) && !all(o) || unknown(o) && !all(w) || !overlap(w.path, o.path) {
				continue
			}
			if !found || before(o.at, best) {
				best, found = o.at, true
			}
		}
		if found && !repeat {
			out[w.at] = best
		}
	}
	return out
}

// randomPath is a part write's path of up to three steps: element ranges, members,
// an element that may be any, or one that could not be worked out.
func randomPath(rng *rand.Rand) []step {
	var path []step
	for n := rng.Intn(4); n > 0; n-- {
		switch rng.Intn(8) {
		case 0:
			return append(path, step{end: true})
		case 1:
			path = append(path, step{unknown: true})
		case 2:
			path = append(path, step{member: string(rune('a' + rng.Intn(2)))})
		default:
			var spans []span
			for k := 1 + rng.Intn(3); k > 0; k-- {
				lo := int64(rng.Intn(12))
				spans = append(spans, span{lo, lo + int64(rng.Intn(3))})
			}
			path = append(path, step{spans: joinSpans(spans)})
		}
	}
	return path
}

// TestConflictsMatchAllPairs checks, on random sets of writes, that conflictsOf
// reports exactly the writes that comparing all pairs does (no write that breaks
// LRM 6.5 is missed, none is invented), each with the earliest it conflicts with.
func TestConflictsMatchAllPairs(t *testing.T) {
	kinds := []string{"continuous", "port", "always_comb", "always_ff", "always_latch", "always", "initial", "final"}
	rng := rand.New(rand.NewSource(1))
	found := 0
	for iter := 0; iter < 20000; iter++ {
		procs := make([]ast.Node, 1+rng.Intn(4))
		for i := range procs {
			procs[i] = &ast.Variable{} // distinct pointers stand for processes
		}
		ws := make([]placedWrite, rng.Intn(12))
		for i := range ws {
			w := &write{
				kind:  kinds[rng.Intn(len(kinds))],
				proc:  procs[rng.Intn(len(procs))],
				whole: rng.Intn(4) == 0,
				at:    ast.Position{Line: i + 1, Character: 1},
			}
			ws[i] = placedWrite{write: w, place: rng.Intn(2)}
			if !w.whole {
				ws[i].path = randomPath(rng)
			}
		}
		rng.Shuffle(len(ws), func(a, b int) { ws[a], ws[b] = ws[b], ws[a] })
		want := refConflicts(ws)
		found += len(want)
		got := map[ast.Position]ast.Position{}
		for _, c := range conflictsOf(slices.Clone(ws), nil) {
			if _, dup := got[c.late.at]; dup {
				t.Fatalf("iter %d: write at %v reported twice", iter, c.late.at)
			}
			got[c.late.at] = c.early.at
		}
		if len(got) != len(want) {
			t.Fatalf("iter %d: reported %v, all pairs %v", iter, got, want)
		}
		for late, early := range want {
			if got[late] != early {
				t.Fatalf("iter %d: write at %v is paired with %v, want the earliest, %v", iter, late, got[late], early)
			}
		}
	}
	if found < 10000 {
		t.Errorf("only %d conflicts", found)
	}
}

// TestConflictsScale guards against comparing each pair: n writes must cost about
// n, not n squared, whether they all conflict or none does.
func TestConflictsScale(t *testing.T) {
	for _, c := range []struct {
		name  string
		write func(i int) placedWrite
		want  func(n int) int
	}{
		{"whole", func(i int) placedWrite {
			return placedWrite{write: &write{kind: "continuous", proc: &ast.Variable{}, whole: true, at: ast.Position{Line: i + 1}}}
		}, func(n int) int { return n - 1 }},
		{"elements", func(i int) placedWrite {
			return placedWrite{write: &write{kind: "continuous", proc: &ast.Variable{}, at: ast.Position{Line: i + 1}}, path: []step{{member: "a"}, {spans: []span{{int64(i), int64(i)}}}}}
		}, func(int) int { return 0 }},
		{"overlapping parts of one process", func(i int) placedWrite {
			return placedWrite{write: &write{kind: "always_comb", at: ast.Position{Line: i + 1}}, path: []step{{spans: []span{{int64(i), int64(i) + 8}}}}}
		}, func(int) int { return 0 }},
	} {
		run := func(n int) time.Duration {
			ws := make([]placedWrite, n)
			for i := range ws {
				ws[i] = c.write(i)
			}
			start := time.Now()
			if got := conflictsOf(ws, nil); len(got) != c.want(n) {
				t.Fatalf("%s: n=%d: %d conflicts, want %d", c.name, n, len(got), c.want(n))
			}
			return time.Since(start)
		}
		run(1000) // warm up
		small, big := run(20000), run(80000)
		if big > 12*small+50*time.Millisecond { // 4x the writes: about 4x the time; pairwise would be 16x
			t.Errorf("%s: 80000 writes took %v against %v for 20000: not linear", c.name, big, small)
		}
	}
}

// TestDriversAreKept edits files around a module with drivers: what its text says
// of them is read again only if the module, or one whose ports it connects or
// names, is another (see keepDrivers).
func TestDriversAreKept(t *testing.T) {
	const m = "module m(i p); logic [3:0] e; assign e[0] = 1; assign e[p.W] = 1; d u(e[1]); endmodule\n"
	srcs := map[string]string{"m.sv": m, "d.sv": "module d(output logic o); endmodule\n", "i.sv": "interface i; parameter W = 0; endinterface\n", "z.sv": "module z; endmodule\n"}
	drivers := func(c *Compilation) *elementDrivers {
		def, ok := c.Lookup("m")
		if !ok {
			t.Fatal("no m")
		}
		s, _ := c.Model().DefinitionScope(def)
		return c.Model().elementDrivers(def, s)
	}
	c := compileFrom(Options{}, nil, incrementalFiles(t, srcs))
	files := map[string]*ast.File{}
	for _, f := range c.files {
		files[f.Path] = f
	}
	was := drivers(c)
	for _, s := range []struct {
		file, text string
		kept       bool
	}{
		{"z.sv", "module z; int v; endmodule\n", true},
		{"d.sv", "module d(input logic o); endmodule\n", false},
		{"z.sv", "", true},
		{"i.sv", "interface i; int W; endinterface\n", false},
		{"d.sv", "", false},
		{"z.sv", "module d(output logic o); endmodule\n", false},
		{"m.sv", m + "\n", false},
	} {
		next := map[string]string{s.file: s.text}
		files[s.file] = incrementalFiles(t, next)[0]
		var all []*ast.File
		for _, f := range files {
			all = append(all, f)
		}
		slices.SortFunc(all, func(a, b *ast.File) int { return strings.Compare(a.Path, b.Path) })
		c = compileFrom(Options{}, c, all)
		now := drivers(c)
		if (now == was) != s.kept {
			t.Errorf("%s: %q: kept: %v, want %v", s.file, s.text, now == was, s.kept)
		}
		was = now
	}
}
