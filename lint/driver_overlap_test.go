package lint

import (
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// refOverlaps is the all-pairs search overlappingStatements replaced: it pairs
// every statement with every later one and keeps the pairs that overlap, for
// the late statement of each pair.
func refOverlaps(c *Context, groups [][]driver) map[ast.Position][]driver {
	out := map[ast.Position][]driver{}
	for i := range groups {
		for j := i + 1; j < len(groups); j++ {
			a, b := groups[i][0], groups[j][0]
			if a.proc == b.proc || !(a.strong || b.strong) {
				continue
			}
			late, early := b, a
			if !before(a.at, b.at) {
				late, early = a, b
			}
			if meet(c, groups[i], groups[j], 0) {
				out[late.at] = append(out[late.at], early)
			}
		}
	}
	return out
}

func randRegion(rng *rand.Rand) []selLevel {
	r := make([]selLevel, rng.Intn(4))
	for i := range r {
		if rng.Intn(3) == 0 {
			r[i] = selLevel{field: string(rune('a' + rng.Intn(3)))}
			continue
		}
		lo := int64(rng.Intn(10))
		hi := lo + int64(rng.Intn(4))
		if rng.Intn(8) == 0 {
			hi = lo - int64(rng.Intn(3)) // reversed
		}
		r[i] = selLevel{lo: lo, hi: hi}
	}
	return r
}

// TestOverlappingStatementsMatchAllPairs checks, on random statements, that the
// clustered search reports exactly the statements the all-pairs search reports,
// each against the earliest statement it overlaps, so no overlap is missed.
func TestOverlappingStatementsMatchAllPairs(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	c := &Context{}
	for iter := 0; iter < 4000; iter++ {
		procs := make([]ast.Node, 1+rng.Intn(4))
		for i := range procs {
			procs[i] = &ast.Always{}
		}
		n := rng.Intn(12)
		groups := make([][]driver, n)
		for i := range groups {
			p := procs[rng.Intn(len(procs))]
			strong := rng.Intn(2) == 0
			at := ast.Position{Line: i + 1, Character: 1}
			for k := 1 + rng.Intn(3); k > 0; k-- { // iterations of one statement
				groups[i] = append(groups[i], driver{proc: p, strong: strong, kind: "continuous", at: at, region: randRegion(rng)})
			}
		}
		rng.Shuffle(n, func(a, b int) { groups[a], groups[b] = groups[b], groups[a] })
		want := refOverlaps(c, groups)
		got := map[ast.Position]driver{}
		for _, o := range overlappingStatements(c, groups) {
			if _, dup := got[o.late.at]; dup {
				t.Fatalf("iter %d: statement at %v reported twice", iter, o.late.at)
			}
			got[o.late.at] = o.early
		}
		if len(got) != len(want) {
			t.Fatalf("iter %d: %d statements reported, all-pairs reports %d\n%+v", iter, len(got), len(want), groups)
		}
		for late, earlies := range want {
			e, ok := got[late]
			if !ok {
				t.Fatalf("iter %d: statement at %v overlaps but is not reported\n%+v", iter, late, groups)
			}
			best := earlies[0]
			for _, o := range earlies[1:] {
				if before(o.at, best.at) {
					best = o
				}
			}
			if e.at != best.at {
				t.Fatalf("iter %d: statement at %v paired with %v, want the earliest, %v", iter, late, e.at, best.at)
			}
		}
	}
}

func disjointDrivers(n int) [][]driver {
	groups := make([][]driver, n)
	for i := range groups {
		groups[i] = []driver{{proc: &ast.Always{}, strong: true, kind: "continuous",
			at: ast.Position{Line: i + 1}, region: []selLevel{{lo: int64(i), hi: int64(i)}}}}
	}
	return groups
}

// TestOverlappingStatementsScale guards against pairing every statement with
// every other. Only statements in a common cluster reach the pairwise search.
func TestOverlappingStatementsScale(t *testing.T) {
	groups := disjointDrivers(20000)
	if got := clusters(groups, allOf(len(groups)), 0); len(got) != 0 {
		t.Fatalf("disjoint writes left %d candidate clusters, want none", len(got))
	}

	// Writing the first bit again should bring just those two writes together.
	last := len(groups) - 1
	groups[last][0].region = groups[0][0].region
	got := clusters(groups, allOf(len(groups)), 0)
	if len(got) != 1 || len(got[0]) != 2 ||
		!slices.Contains(got[0], 0) || !slices.Contains(got[0], last) {
		t.Fatalf("want just the first and last writes together, got %d clusters", len(got))
	}
}

func BenchmarkOverlappingStatements(b *testing.B) {
	for _, n := range []int{20000, 80000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			groups := disjointDrivers(n)
			c := &Context{}
			for b.Loop() {
				if got := overlappingStatements(c, groups); len(got) != 0 {
					b.Fatalf("got %d overlaps, want none", len(got))
				}
			}
		})
	}
}

// An instance is analysed once for each specialization: the overlap that only
// L=2 makes is found although an instance with L=0 comes first, and two
// instances with L=2 report it once.
func TestOverlappingDriversOncePerSpecialization(t *testing.T) {
	got := findings(t, "overlapping-drivers", `module leaf #(parameter int L = 0) (input logic a);
  logic [7:0] v;
  assign v[3:0] = {4{a}};
  if (L > 0) begin : g
    always_comb v[L+3:L] = {4{a}};
  end
endmodule
module top (input logic a);
  leaf #(0) u0 (a);
  leaf #(0) u1 (a);
  leaf #(2) u2 (a);
  leaf #(2) u3 (a);
  leaf #(4) u4 (a);
endmodule
`)
	want := []string{`bits of "v" are driven by a continuous assignment and by always_comb`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestOverlappingDriversSkipNets leaves nets alone, those declared with a data
// type after a net type included ("wire logic", LRM 6.7.1): their drivers are
// resolved. A variable port with the same type is still checked.
func TestOverlappingDriversSkipNets(t *testing.T) {
	got := findings(t, "overlapping-drivers", `module top (input logic a, output wire logic [7:0] o, output logic [7:0] v);
  wire logic [7:0] w;
  assign w[3:0] = {4{a}};
  assign w[5:2] = {4{a}};
  assign o[3:0] = {4{a}};
  assign o[5:2] = {4{a}};
  assign v[3:0] = {4{a}};
  assign v[5:2] = {4{a}};
endmodule
`)
	if len(got) != 1 || !strings.Contains(got[0], `"v"`) {
		t.Errorf("got %q, want one finding for v", got)
	}
}
