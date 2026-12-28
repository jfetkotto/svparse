package sema

import (
	"math/rand"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
)

// refConflicts is the all-pairs check driverConflicts replaced: every pair of
// writes is compared and each conflicting pair is reported at the later write,
// unless an earlier write of the same process covers the same extent. Writes
// are keyed by position, which is unique here.
func refConflicts(m *Model, ws []write) map[ast.Position][]write {
	coexist := func(a, b *Scope) bool {
		branches := func(s *Scope) map[*Scope]bool {
			out := map[*Scope]bool{}
			for ; s != nil; s = s.Parent {
				if m.conditional[s] {
					out[s] = true
				}
			}
			return out
		}
		ba, bb := branches(a), branches(b)
		if len(ba) != len(bb) {
			return false
		}
		for s := range ba {
			if !bb[s] {
				return false
			}
		}
		return true
	}
	out := map[ast.Position][]write{}
	excl := func(w write) bool { return w.kind == "continuous" || w.kind == "port" || exclusiveKind(w.kind) }
	repeat := func(w write) bool {
		for _, o := range ws {
			if o.proc == w.proc && before(o.at, w.at) && coexist(w.scope, o.scope) && extentKey(o) == extentKey(w) {
				return true
			}
		}
		return false
	}
	for i, w := range ws {
		for j, o := range ws {
			if j <= i || o.proc == w.proc || !coexist(w.scope, o.scope) {
				continue
			}
			if !(excl(w) || excl(o)) {
				continue
			}
			if !(w.whole || o.whole) && (len(w.path) == 0 || len(o.path) == 0 || !overlap(w.path, o.path)) {
				continue
			}
			late, early := w, o
			if before(w.at, o.at) {
				late, early = o, w
			}
			if !repeat(late) {
				out[late.at] = append(out[late.at], early)
			}
		}
	}
	return out
}

// randomPath is a part write's path: an element range, any element, or none
// worked out.
func randomPath(rng *rand.Rand) []step {
	switch rng.Intn(4) {
	case 0:
		return nil
	case 1:
		return []step{{end: true}}
	}
	lo := int64(rng.Intn(4))
	return []step{{spans: []span{{lo, lo + int64(rng.Intn(2))}}}}
}

// TestDriverConflictsMatchAllPairs checks, on random sets of writes, that the
// fast check reports exactly the writes the all-pairs check reports (no write
// that breaks LRM 6.5 is missed, none is invented) and that each one is paired
// with the earliest write it conflicts with.
func TestDriverConflictsMatchAllPairs(t *testing.T) {
	kinds := []string{"continuous", "port", "always_comb", "always_ff", "always_latch", "always", "initial", "final"}
	rng := rand.New(rand.NewSource(1))
	for iter := 0; iter < 3000; iter++ {
		root := &Scope{}
		m := &Model{conditional: map[*Scope]bool{}}
		scopes := []*Scope{root}
		for k := rng.Intn(5); k > 0; k-- {
			s := &Scope{Parent: scopes[rng.Intn(len(scopes))]}
			if rng.Intn(3) > 0 {
				m.conditional[s] = true
			}
			scopes = append(scopes, s)
		}
		procs := make([]ast.Node, 1+rng.Intn(4))
		for i := range procs {
			procs[i] = &ast.Variable{} // distinct pointers stand for processes
		}
		n := rng.Intn(9)
		ws := make([]write, n)
		for i := range ws {
			ws[i] = write{
				kind:  kinds[rng.Intn(len(kinds))],
				proc:  procs[rng.Intn(len(procs))],
				whole: rng.Intn(3) == 0,
				at:    ast.Position{Line: i + 1, Character: 1},
				scope: scopes[rng.Intn(len(scopes))],
			}
			if !ws[i].whole {
				ws[i].path = randomPath(rng)
			}
		}
		rng.Shuffle(n, func(a, b int) { ws[a], ws[b] = ws[b], ws[a] })
		want := refConflicts(m, ws)
		got := map[ast.Position]write{}
		for _, c := range m.driverConflicts(ws, &nestedPlaces{m: m}) {
			if _, dup := got[c.late.at]; dup {
				t.Fatalf("iter %d: write at %v reported twice", iter, c.late.at)
			}
			got[c.late.at] = c.early
		}
		if len(got) != len(want) {
			t.Fatalf("iter %d: reported %d writes, all-pairs reports %d\nwrites %+v", iter, len(got), len(want), ws)
		}
		for late, earlies := range want {
			e, ok := got[late]
			if !ok {
				t.Fatalf("iter %d: write at %v conflicts but is not reported", iter, late)
			}
			best := earlies[0]
			for _, o := range earlies[1:] {
				if before(o.at, best.at) {
					best = o
				}
			}
			if e.at != best.at {
				t.Fatalf("iter %d: write at %v paired with %v, want the earliest, %v", iter, late, e.at, best.at)
			}
		}
	}
}

// TestDriverConflictsScale guards against a return to pairwise comparison: n
// writes from n processes to one variable must cost about n, not n squared.
func TestDriverConflictsScale(t *testing.T) {
	run := func(n int) time.Duration {
		ws := make([]write, n)
		for i := range ws {
			ws[i] = write{kind: "continuous", proc: &ast.Variable{}, whole: true, at: ast.Position{Line: i + 1}, scope: &Scope{}}
		}
		m := &Model{}
		start := time.Now()
		if got := m.driverConflicts(ws, &nestedPlaces{m: m}); len(got) != n-1 {
			t.Fatalf("n=%d: %d conflicts, want %d", n, len(got), n-1)
		}
		return time.Since(start)
	}
	run(1000) // warm up
	small, big := run(20000), run(80000)
	if big > 12*small+50*time.Millisecond { // 4x the writes: about 4x the time; pairwise would be 16x
		t.Errorf("80000 writes took %v against %v for 20000: not linear", big, small)
	}
}
