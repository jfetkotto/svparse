package sema

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

func ic(v int64) Const { return intConst(svint.FromInt64(32, v).AsSigned()) }

// plainOf writes out the elements of c one by one.
func plainOf(c Const) Const {
	return Const{Kind: ConstArray, Elems: append([]Const{}, c.dense()...)}
}

// A compact array reads as its plain form does, element by element, and the
// two are the same value: equal, hashed alike, shown alike.
func TestCompactConstReadsAsPlain(t *testing.T) {
	a, b, x := ic(1), ic(2), ic(9)
	cases := map[string]Const{
		"fill":        fillConst(a, 5),
		"replication": compactConst([]Const{a, b}, []PatternRun{{2, 3}}),
		"keys":        compactConst([]Const{a, x, a, b}, []PatternRun{{1, 2}, {1, 1}, {1, 4}, {1, 1}}),
		"mixed":       compactConst([]Const{a, b, x, b, a}, []PatternRun{{2, 1}, {1, 3}, {2, 2}}),
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if c.runs == nil {
				t.Fatal("not compact")
			}
			var want []Const
			for e := range c.Elements() {
				want = append(want, e)
			}
			if c.Len() != len(want) {
				t.Fatalf("Len %d, Elements %d", c.Len(), len(want))
			}
			for i := range want {
				if !c.Elem(i).Identical(want[i]) {
					t.Errorf("Elem(%d) = %v, want %v", i, c.Elem(i), want[i])
				}
			}
			if c.Elem(-1).Kind != ConstInt || c.Elem(-1).Int.Valid() || c.Elem(c.Len()).Int.Valid() {
				t.Error("an element outside is not the zero Const")
			}
			p := plainOf(c)
			if !c.Identical(p) || !p.Identical(c) || c.Hash() != p.Hash() || c.String() != p.String() {
				t.Errorf("%v and its plain form %v differ", c, p)
			}
			if !c.Elems[0].Identical(want[0]) || !c.Elems[len(c.Elems)-1].Identical(want[len(want)-1]) {
				t.Error("Elems do not start and end as the elements do")
			}
			for n := 0; n <= c.Len(); n++ {
				if got := c.prefix(n); !got.Identical(Const{Kind: ConstArray, Elems: want[:n]}) {
					t.Errorf("prefix(%d) = %v", n, got)
				}
			}
			for i := range want {
				w := append([]Const{}, want...)
				w[i] = ic(7)
				got := c.withElem(i, ic(7))
				if !got.Identical(Const{Kind: ConstArray, Elems: w}) {
					t.Errorf("withElem(%d) = %v", i, got)
				}
				if !c.Identical(p) {
					t.Fatalf("withElem(%d) changed its source", i)
				}
			}
			runs := c.Runs()
			runs[0].Times = 100
			if c.Runs()[0].Times == 100 {
				t.Error("Runs is not a copy")
			}
		})
	}
	if got := compactConst([]Const{a, b}, []PatternRun{{1, 1}, {1, 1}}); got.runs != nil || got.Len() != 2 || got.Runs() != nil {
		t.Errorf("runs given once make a plain value, got %v", got.Runs())
	}
	if !fillConst(a, 3).Identical(compactConst([]Const{a, a}, []PatternRun{{1, 1}, {1, 2}})) {
		t.Error("two compact forms of one value differ")
	}
	if fillConst(a, 3).Identical(fillConst(a, 4)) || fillConst(a, 3).Identical(fillConst(b, 3)) {
		t.Error("different values are identical")
	}
}

// A compact constant too large to list is shown by its runs, in the form of
// a replication; one that fits is listed as before.
func TestCompactConstString(t *testing.T) {
	if got := fillConst(ic(1), 3).String(); got != "'{32'sh00000001, 32'sh00000001, 32'sh00000001}" {
		t.Errorf("small fill = %s", got)
	}
	big := compactConst([]Const{ic(1), ic(2)}, []PatternRun{{1, 1}, {1, maxConstDense}})
	if got := big.String(); got != fmt.Sprintf("'{32'sh00000001, %d{32'sh00000002}}", maxConstDense) {
		t.Errorf("large = %s", got)
	}
	nested := fillConst(fillConst(ic(3), 2048), 1024)
	if got := nested.String(); got != "'{1024{'{2048{32'sh00000003}}}}" {
		t.Errorf("nested = %.80s (%d bytes)", got, len(got))
	}
}

// A large constant whose elements repeat costs what is written in it: each
// of these parameters holds a handful of values, whatever its size, and
// reads back element by element. These were over the limit of 2^20 values
// that held until constants were compact; 2^24 values is the size of array
// LRM 7.4.2 asks a tool to allow.
func TestLargeConstantsAreCompact(t *testing.T) {
	m, c := model(t, `module top;
  localparam logic [7:0] B [1024][2048] = '{default: 8'd7};
  localparam int I [2**21] = '{default: 3};
  localparam int C [2**21] = I;
  localparam logic [7:0] R [16777216] = '{8388608{8'h1, 8'h2}};
  localparam int K [2**22] = '{5: 9, 4194303: 8, default: 1};
  localparam int S [4096][4096] = '{default: 2};
  localparam int Q [$] = '{3000000{4}};
  localparam int X = B[3][5] + I[2097151] + C[0] + R[16777215] + K[5] + K[6] + K[4194303] + S[4095][4095] + Q[2999999];
  localparam bit EQ = I == C;
  localparam bit NE = I != C;
endmodule`)
	top := defScope(t, m, c, "top")
	value := func(name string) Const {
		t.Helper()
		sym, ok := top.Own(name)
		if !ok {
			t.Fatalf("no parameter %s", name)
		}
		v, ds := m.ParamValue(sym, nil)
		if len(ds) != 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		return v
	}
	for _, tc := range []struct {
		name string
		len  int
	}{{"B", 1024}, {"I", 1 << 21}, {"C", 1 << 21}, {"R", 1 << 24}, {"K", 1 << 22}, {"S", 4096}, {"Q", 3000000}} {
		v := value(tc.name)
		if v.Len() != tc.len || v.runs == nil || len(v.Elems) > 4 {
			t.Errorf("%s: Len %d, %d items, runs %v", tc.name, v.Len(), len(v.Elems), v.Runs())
		}
	}
	if got, _ := value("X").Int64(); got != 7+3+3+2+9+1+8+2+4 {
		t.Errorf("X = %d", got)
	}
	if got, _ := value("EQ").Int64(); got != 1 {
		t.Error("I == C is false")
	}
	if got, _ := value("NE").Int64(); got != 0 {
		t.Error("I != C is true")
	}
	if a, b := value("I"), value("C"); a.Hash() != b.Hash() || !a.Identical(b) {
		t.Error("I and its copy C differ")
	}
}

// A constant function writes a compact array as it would a plain one: a
// small one is written out on its first store, one of more than
// maxConstDense elements has the run holding the element split, and neither
// store shows through a copy (see Const.Elems).
func TestConstantFunctionWritesCompactArrays(t *testing.T) {
	m, c := model(t, `module top;
  localparam int P [8] = '{default: 4};
  function automatic int fsmall();
    int a [8] = P;
    int b [8];
    int q [$] = '{3{5}};
    b = a;
    a[2] = 1;
    q.push_back(6);
    q[0] = 2;
    return a[2] * 1000 + b[2] * 100 + P[2] * 10 + q[0] + q[3] + q.size() + a.sum();
  endfunction
  function automatic int flarge();
    int a [2**21];
    int b [2**21];
    int s = 0;
    a[100] = 5;
    b = a;
    a[100] = 6;
    a[2097151] = 7;
    a[0] = 8;
    foreach (b[i]) begin
      if (i > 200) break;
      s += b[i];
    end
    return a[100] * 1000 + b[100] * 100 + a[2097151] * 10 + a[0] + a[99] + s;
  endfunction
  function automatic int nested();
    int a [4096][4096];
    int b [4096][4096];
    a[1][2] = 3;
    b = a;
    a[1][2] = 4;
    a[4095][4095] = 5;
    return a[1][2] * 100 + b[1][2] * 10 + a[4095][4095] + b[4095][4095] + a[0][0];
  endfunction
  localparam int SMALL = fsmall();
  localparam int LARGE = flarge();
  localparam int NESTED = nested();
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		name string
		want int64
	}{
		{"SMALL", 1000 + 400 + 40 + 2 + 6 + 4 + 4*7 + 1},
		{"LARGE", 6000 + 500 + 70 + 8 + 0 + 5},
		{"NESTED", 400 + 30 + 5},
	} {
		sym, _ := top.Own(tc.name)
		v, ds := m.ParamValue(sym, nil)
		if got, _ := v.Int64(); len(ds) != 0 || got != tc.want {
			t.Errorf("%s = %v %v, want %d", tc.name, v, ds, tc.want)
		}
	}
}

// What would write a compact array out element by element is held to
// maxConstDense values, as building any constant one value at a time is: a
// limit of this tool, citing no clause.
func TestCompactArrayWrittenOutIsLimited(t *testing.T) {
	m, c := model(t, `module top;
  localparam int P [2**21] = '{default: 1};
  localparam int S = P.sum();
  function automatic int push();
    int q [$] = '{2097152{1}};
    q.push_back(2);
    return q.size();
  endfunction
  localparam int Q = push();
  typedef int row_t [2048];
  function automatic int rows();
    int t [1024][2048];
    row_t r;
    for (int i = 0; i < 1024; i++) begin
      r[0] = i;
      t[i] = r;
    end
    return t[1023][0];
  endfunction
  localparam int R = rows();
endmodule`)
	top := defScope(t, m, c, "top")
	// R stores 1024 different rows of 2048 values into a table too large to
	// hold whole: past 2^20 values held one by one it is refused.
	for _, name := range []string{"S", "Q", "R"} {
		sym, _ := top.Own(name)
		_, ds := m.ParamValue(sym, nil)
		if len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit || ds[0].Clause != "" || !strings.Contains(ds[0].Message, "1048576") {
			t.Errorf("%s: want one constant-limit at 1048576 values, got %v", name, ds)
		}
	}
}

// FuzzCompactConst checks, for runs made from any bytes, that a compact array
// reads, compares, hashes, shortens and takes a store as its plain form
// does, and that no index read from it panics.
func FuzzCompactConst(f *testing.F) {
	f.Add([]byte{1, 3, 2, 2, 1, 1}, 4, 2)
	f.Add([]byte{3, 1, 1, 9}, 0, -1)
	f.Fuzz(func(t *testing.T, spec []byte, at, n int) {
		var elems []Const
		var runs []PatternRun
		for i := 0; i+1 < len(spec) && len(runs) < 8; i += 2 {
			l, times := int(spec[i]%3)+1, int(spec[i+1]%5)
			for k := range l {
				elems = append(elems, ic(int64((i+k)%3)))
			}
			runs = append(runs, PatternRun{l, times})
		}
		c := compactConst(elems, runs)
		p := plainOf(c)
		if c.Len() != p.Len() || !c.Identical(p) || c.Hash() != p.Hash() || c.String() != p.String() {
			t.Fatalf("%v differs from its plain form %v", c, p)
		}
		_ = c.Elem(at)
		if c.runs != nil {
			again := compactConst(c.Elems, c.Runs())
			if fmt.Sprint(again.Runs()) != fmt.Sprint(c.Runs()) || !again.Identical(c) {
				t.Fatalf("normal form %v is not kept: %v", c.Runs(), again.Runs())
			}
		}
		// The same value written with its runs regrouped, a run cut in two
		// runs and a block given twice as long half as often, has the same
		// shape (the normal form is not canonical for every shape: see
		// normalizeSegs).
		if c.runs != nil {
			var items []Const
			var regroup []PatternRun
			for k, r := range c.runs.runs {
				block := c.Elems[c.runs.first[k] : c.runs.first[k]+r.Len]
				switch {
				case r.Times%2 == 0 && r.Times >= 4 && (at+k)%2 == 0:
					items = append(append(items, block...), block...)
					regroup = append(regroup, PatternRun{2 * r.Len, r.Times / 2})
				case r.Times >= 4:
					items = append(append(items, block...), block...)
					regroup = append(regroup, PatternRun{r.Len, 2}, PatternRun{r.Len, r.Times - 2})
				default:
					items = append(items, block...)
					regroup = append(regroup, r)
				}
			}
			other := compactConst(items, regroup)
			if fmt.Sprint(other.Runs()) != fmt.Sprint(c.Runs()) || fmt.Sprint(other.Elems) != fmt.Sprint(c.Elems) || other.Hash() != c.Hash() {
				t.Fatalf("%v %v regrouped as %v %v has shape %v %v", c.Runs(), c.Elems, regroup, items, other.Runs(), other.Elems)
			}
		}
		if c.runs == nil || c.Len() == 0 {
			return
		}
		i := ((at % c.Len()) + c.Len()) % c.Len()
		w := append([]Const{}, p.Elems...)
		w[i] = ic(7)
		if got := c.withElem(i, ic(7)); !got.Identical(Const{Kind: ConstArray, Elems: w}) {
			t.Fatalf("withElem(%d) = %v", i, got)
		}
		k := ((n % (c.Len() + 1)) + c.Len() + 1) % (c.Len() + 1)
		if got := c.prefix(k); !got.Identical(Const{Kind: ConstArray, Elems: p.Elems[:k]}) {
			t.Fatalf("prefix(%d) = %v", k, got)
		}
	})
}

// Two shapes of one value are put in one normal form: a block that is a
// shorter one repeated, a run moved left over a literal ending as its block
// does, a literal holding a whole copy of the block beside it. So the value
// is shown and hashed alike, and an instance signature built from its text
// (elab) is shared.
func TestCompactConstNormalForm(t *testing.T) {
	a, b := ic(1), ic(2)
	const n = 1 << 23
	for _, tc := range []struct {
		name string
		x, y Const
	}{
		{"pairs of one item", compactConst([]Const{a, a}, []PatternRun{{2, n / 2}}), fillConst(a, n)},
		{"a block given twice", compactConst([]Const{a, b, a, b}, []PatternRun{{4, n / 4}}), compactConst([]Const{a, b}, []PatternRun{{2, n / 2}})},
		{"turned block", compactConst([]Const{a, b, a}, []PatternRun{{1, 1}, {2, n}}), compactConst([]Const{a, b, a}, []PatternRun{{2, n}, {1, 1}})},
		{"a copy beside the run", compactConst([]Const{a, a}, []PatternRun{{1, 1}, {1, n}}), fillConst(a, n+1)},
	} {
		if fmt.Sprint(tc.x.Runs()) != fmt.Sprint(tc.y.Runs()) || len(tc.x.Elems) != len(tc.y.Elems) {
			t.Errorf("%s: runs %v and %v", tc.name, tc.x.Runs(), tc.y.Runs())
		}
		if tc.x.String() != tc.y.String() || tc.x.Hash() != tc.y.Hash() || !tc.x.Identical(tc.y) {
			t.Errorf("%s: %.60s and %.60s differ", tc.name, tc.x.String(), tc.y.String())
		}
	}
	if got, want := compactConst([]Const{a, b, a, b}, []PatternRun{{4, n / 4}}).String(), fmt.Sprintf("'{%d{32'sh00000001, 32'sh00000002}}", n/2); got != want {
		t.Errorf("String = %s, want %s", got, want)
	}
	// An array of rows that is plain, as writing one row out leaves it, is
	// shown as the compact one of the same rows is, by its runs: its two
	// different rows are listed, not its 2^24 values.
	row := fillConst(ic(0), 4096)
	first := compactConst([]Const{ic(1), ic(0)}, []PatternRun{{1, 1}, {1, 4095}})
	elems := []Const{first}
	for range 4095 {
		elems = append(elems, row)
	}
	plain := Const{Kind: ConstArray, Elems: elems}
	compact := compactConst([]Const{first, row}, []PatternRun{{1, 1}, {1, 4095}})
	if p, c := plain.String(), compact.String(); p != c || len(p) > 1<<18 {
		t.Errorf("plain rows show as %.80s (%d bytes), compact as %.80s", p, len(p), c)
	}
	if plain.Hash() != compact.Hash() {
		t.Error("plain and compact rows hash apart")
	}
}

// Two values are compared once for each pair of items that repeat together,
// not once per element (see eachPair).
func TestEachPairComparesByRuns(t *testing.T) {
	a, b := ic(1), ic(2)
	const n = 6 << 20
	count := func(x, y Const) int {
		calls := 0
		eachPair(x, y, func(int, Const, Const) bool { calls++; return true })
		return calls
	}
	// fromSegs takes shapes as they are, so that these are not normalised
	// into one shape first.
	fill := fromSegs([]seg{{[]Const{a}, n}})
	pairs := fromSegs([]seg{{[]Const{a, a}, n / 2}})
	six := fromSegs([]seg{{[]Const{a, b, a, b, a, b}, n / 6}})
	two := fromSegs([]seg{{[]Const{a, b}, n / 2}})
	if got := count(fill, pairs); got > 2 {
		t.Errorf("fill against pairs: %d calls", got)
	}
	if got := count(six, two); got > 6 {
		t.Errorf("blocks of six against blocks of two: %d calls", got)
	}
	plain := Const{Kind: ConstArray, Elems: []Const{a, b, a, b, a, b, a}}
	if got := count(plain, plain); got != 7 {
		t.Errorf("plain values: %d calls, want 7", got)
	}
}

const aggCmpSrc = `module top;
  typedef int arr_t [4096];
  function automatic arr_t ramp(int n);
    arr_t a;
    foreach (a[i]) a[i] = n == 0 ? i % 2 + 1 : i * n;
    return a;
  endfunction
  localparam int A [4096] = ramp(1);
  localparam int B [4096] = ramp(1);
  localparam int ALT [4096] = ramp(0);
  localparam int V [4096] = '{2048{1, 2}};
  localparam int X [2**16] = '{default: 1};
  localparam int Z [2**16] = '{(2**15){1, 1}};
  localparam int Y [2**16] = '{(2**15){1, 2}};
  localparam int W [2**16] = '{(2**14){1, 2, 1, 2}};
  function automatic int cmp_plain();
    int k = 0;
    for (int i = 0; i < 40; i++) if (A == B) k++;
    return k;
  endfunction
  function automatic int cmp_mixed();
    int k = 0;
    for (int i = 0; i < 40; i++) if (ALT == V) k++;
    return k;
  endfunction
  function automatic int cmp_runs();
    int k = 0;
    for (int i = 0; i < 20; i++) if (X == Z && Y == W && X != Y) k++;
    return k;
  endfunction
  typedef int big_t [2**21];
  function automatic big_t marks(int n);
    big_t t = '{default: 0};
    for (int i = 0; i < n; i++) t[2 * i] = 1;
    return t;
  endfunction
  localparam big_t M1 = marks(100);
  localparam big_t M2 = marks(100);
  function automatic int cmp_compact(int n);
    int k = 0;
    for (int i = 0; i < n; i++) if (M1 == M2) k++;
    return k;
  endfunction
  function automatic int r4(bit param);
    int a [4096];
    int z [4096];
    int c = 0;
    foreach (a[i]) a[i] = 0;
    for (int k = 0; k < 300; k++) if (param ? a == V0 : a === z) c++;
    return c;
  endfunction
  localparam int V0 [4096] = '{default: 0};
endmodule`

// A comparison devel could not have made counts against the step budget, a
// step for each pair of elements compared: 400 comparisons of two compact
// tables of 2^21 elements, each with a hundred stores in it, compare 200
// pairs each, far more work than the loop's statements. Any
// other comparison is not charged, as none was on devel: forty of two plain
// arrays, or of a plain array and a compact one of 4096 elements, fit in the
// budget their reading needs (about 47000 steps; charging each pair would
// add 163840). r4 compares an array written out by stores with an untouched
// one, and with a '{default: 0} parameter, 300 times each in 200000 steps,
// which charging would take past 1.2 million. Compact arrays that repeat
// compare in steps of their runs: the sixty comparisons of 2^16-element
// arrays in cmp_runs cost a few hundred steps, where comparing element by
// element would cost almost four million.
func TestAggregateCompareCountsSteps(t *testing.T) {
	m, c := model(t, aggCmpSrc)
	top := defScope(t, m, c, "top")
	for _, name := range []string{"A", "B", "ALT", "V", "X", "Z", "Y", "W", "M1", "M2", "V0"} {
		sym, _ := top.Own(name)
		if _, ds := m.ParamValue(sym, nil); len(ds) != 0 {
			t.Fatalf("%s: %v", name, ds)
		}
	}
	for _, tc := range []struct {
		expr  string
		steps int
		want  int64
	}{
		{"cmp_plain()", 100000, 40},
		{"cmp_mixed()", 100000, 40},
		{"r4(0)", 200000, 300},
		{"r4(1)", 200000, 300},
		{"cmp_runs()", 3000, 20},
	} {
		v, ds := m.Eval(top, parseExprText(t, tc.expr), &Env{MaxSteps: tc.steps})
		if got, _ := v.Int64(); len(ds) != 0 || got != tc.want {
			t.Errorf("%s = %v %v, want %d in %d steps", tc.expr, v, ds, tc.want, tc.steps)
		}
	}
	// The function's own evaluation works out M1 and M2 again, for about
	// 10000 steps; each comparison then compares 200 pairs.
	if v, ds := m.Eval(top, parseExprText(t, "cmp_compact(1)"), &Env{MaxSteps: 50000}); len(ds) != 0 || v.String() != "32'sh00000001" {
		t.Errorf("one comparison of two compact tables = %v %v", v, ds)
	}
	_, ds := m.Eval(top, parseExprText(t, "cmp_compact(400)"), &Env{MaxSteps: 50000})
	if len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit {
		t.Errorf("400 comparisons of two compact tables: want the step limit, got %v", ds)
	}
}

// A table too large to hold whole holds at most maxConstDense values one by
// one, however many of its rows a constant function writes into and however
// many such tables it has: the rest stay compact, a run split around each
// element written (see interp.setPath). The values read back as written.
func TestLargeTableWritesHoldBoundedValues(t *testing.T) {
	m, c := model(t, `module top;
  typedef int tab_t [1024][2048];
  typedef struct { tab_t a; tab_t b; } two_t;
  function automatic tab_t diag(int k);
    tab_t t;
    for (int i = 0; i < 1024; i++) t[i][i] = i + k;
    return t;
  endfunction
  function automatic two_t both();
    two_t s;
    for (int i = 0; i < 1024; i++) begin
      s.a[i][i] = i;
      s.b[i][2047 - i] = i;
    end
    return s;
  endfunction
  localparam tab_t D = diag(1);
  localparam two_t S = both();
  localparam int R = D[1023][1023] + D[5][6] + D[0][0] + S.a[7][7] + S.b[7][2040] + S.b[7][7];
endmodule`)
	top := defScope(t, m, c, "top")
	value := func(name string) Const {
		t.Helper()
		sym, _ := top.Own(name)
		v, ds := m.ParamValue(sym, nil)
		if len(ds) != 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		return v
	}
	// Each table has 2^21 values; written out row by row they would hold
	// them all. The outer arrays and the split rows add a few per row. Each
	// parameter is evaluated on its own, as elaboration does in order.
	for _, name := range []string{"D", "S"} {
		if n := value(name).cells(4 * maxConstDense); n > maxConstDense+8*1024 {
			t.Errorf("%s holds %d values one by one, more than %d", name, n, maxConstDense)
		}
	}
	if got, _ := value("R").Int64(); got != 1024+0+1+7+7+0 {
		t.Errorf("R = %d", got)
	}
}

// A value whose outer array was written out, with rows that repeat, is shown
// by its runs as a compact one is: the 2^24 values of this table are not
// listed one by one. It is the value of the pattern that says the same.
func TestWrittenTableShownByRuns(t *testing.T) {
	m, c := model(t, `module top;
  typedef int tab_t [4096][4096];
  function automatic tab_t one();
    tab_t t;
    t[0][0] = 1;
    return t;
  endfunction
  localparam tab_t K = one();
  localparam tab_t P = '{0: '{0: 1, default: 0}, default: '{default: 0}};
endmodule`)
	top := defScope(t, m, c, "top")
	var vs []Const
	for _, name := range []string{"K", "P"} {
		sym, _ := top.Own(name)
		v, ds := m.ParamValue(sym, nil)
		if len(ds) != 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		vs = append(vs, v)
	}
	k, p := vs[0].String(), vs[1].String()
	if k != p || len(k) > 1<<18 {
		t.Errorf("K shows as %.80s (%d bytes), P as %.80s (%d bytes)", k, len(k), p, len(p))
	}
	if vs[0].Hash() != vs[1].Hash() || !vs[0].Identical(vs[1]) {
		t.Error("K and P differ")
	}
}

// A constant function stopped by the step budget reports that and nothing
// else: the expressions that then fail fail for want of the values it
// stopped, not for being not constant.
func TestNoErrorAfterStepLimit(t *testing.T) {
	m, c := model(t, `module top;
  localparam int A [64] = '{default: 1};
  function automatic int f();
    int s;
    foreach (A[i]) s += A[i];
    return s;
  endfunction
  localparam int S = f();
endmodule`)
	top := defScope(t, m, c, "top")
	sym, _ := top.Own("S")
	// The budget runs out at a different node for each size, among them
	// the "A" of "A[i]" (every eighth).
	for n := 1; n <= 200; n++ {
		if _, ds := m.ParamValue(sym, &Env{MaxSteps: n}); len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit {
			t.Fatalf("budget %d: want only the step limit, got %v", n, ds)
		}
	}
}

// Storing into a value repeating a long block splits the run in work linear
// in the block: the run moves left over the changed copy in one step, not an
// item at a time, and the store is charged a step for each item before it
// is done.
func TestRunSplitIsLinear(t *testing.T) {
	work := func(b int) (compares int, allocs float64) {
		block := make([]Const, b)
		for i := range block {
			block[i] = ic(int64(i))
		}
		c := compactConst(block, []PatternRun{{b, 64}})
		allocs = testing.AllocsPerRun(1, func() { c.withElem(b, ic(99)) })
		// What withElem hands normalizeSegs: a copy, the copy with the
		// store, and the rest of the run.
		changed := append([]Const{}, block...)
		changed[0] = ic(99)
		segs := []seg{{block, 1}, {changed, 1}, {block, 62}}
		normalizeSegsBy(segs, func(a, b Const) bool { compares++; return sameConst(a, b, 0) })
		return compares, allocs
	}
	c1, a1 := work(2048)
	c2, a2 := work(8192)
	if c2 > 5*c1 || a2 > a1+8 {
		t.Errorf("block 2048: %d compares, %.0f allocations; block 8192: %d, %.0f", c1, a1, c2, a2)
	}
	if got, want := compactConst(block4(), []PatternRun{{4, 3}}).withElem(4, ic(99)), (Const{Kind: ConstArray, Elems: []Const{ic(0), ic(1), ic(2), ic(3), ic(99), ic(1), ic(2), ic(3), ic(0), ic(1), ic(2), ic(3)}}); !got.Identical(want) {
		t.Errorf("store = %v", got)
	}
	m, c := model(t, `module top;
  typedef int tab_t [2**21];
  localparam tab_t P = '{512{`+seqText(4096)+`}};
  function automatic int store();
    tab_t t = P;
    t[4096] = 99;
    return t[4096];
  endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	p, _ := top.Own("P")
	if _, ds := m.ParamValue(p, nil); len(ds) != 0 {
		t.Fatal(ds)
	}
	if _, ds := m.Eval(top, parseExprText(t, "store()"), &Env{MaxSteps: 3000}); len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit {
		t.Errorf("a store splitting a run of 4096 items in 3000 steps: want the step limit, got %v", ds)
	}
	if v, ds := m.Eval(top, parseExprText(t, "store()"), &Env{MaxSteps: 6000}); len(ds) != 0 || v.String() != "32'sh00000063" {
		t.Errorf("store() = %v %v", v, ds)
	}
}

func block4() []Const { return []Const{ic(0), ic(1), ic(2), ic(3)} }

func seqText(n int) string {
	var sb strings.Builder
	for i := range n {
		if i > 0 {
			sb.WriteString(", ")
		}
		fmt.Fprint(&sb, i)
	}
	return sb.String()
}

// A table passed to a function is converted for the call, and a compact one
// is charged for its items, not its elements: twelve calls with a 2^24-byte
// table fit in a budget of 2000 steps.
func TestCompactConversionChargesItems(t *testing.T) {
	m, c := model(t, `module top;
  typedef byte tab_t [1<<24];
  localparam tab_t T = '{default: 8'h3};
  function automatic int rd(tab_t t, int i);
    return t[i];
  endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	sym, _ := top.Own("T")
	if _, ds := m.ParamValue(sym, nil); len(ds) != 0 {
		t.Fatal(ds)
	}
	v, ds := m.Eval(top, parseExprText(t, "rd(T,0)+rd(T,1)+rd(T,2)+rd(T,3)+rd(T,4)+rd(T,5)+rd(T,6)+rd(T,7)+rd(T,8)+rd(T,9)+rd(T,10)+rd(T,11)"), &Env{MaxSteps: 2000})
	if got, _ := v.Int64(); len(ds) != 0 || got != 36 {
		t.Errorf("twelve calls = %v %v, want 36 in 2000 steps", v, ds)
	}
}

// Dynamic arrays and queues are bounded per value where they are made, as on
// devel, and share no budget across the evaluation: each of these copies or
// makes more than 2^20 values in all, but never holds more than a few hundred
// thousand at once, and is evaluated as devel did.
func TestDynamicArraysShareNoBudget(t *testing.T) {
	m, c := model(t, `module top;
  typedef int da_t [];
  function automatic int copies();
    int d [];
    int c [];
    int s = 0;
    d = new[16384];
    for (int k = 0; k < 100; k++) begin
      c = d;
      c[k] = 7;
      s += c[k];
    end
    return s;
  endfunction
  function automatic int touch(da_t d, int k); d[k] = k; return d[k] + d.size(); endfunction
  function automatic int by_value();
    da_t d;
    int s = 0;
    d = new[300000];
    for (int k = 0; k < 4; k++) s += touch(d, k);
    return s;
  endfunction
  function automatic int rows();
    da_t t [4];
    for (int k = 0; k < 4; k++) begin
      t[k] = new[300000];
      t[k][5] = k;
    end
    return t[3][5] + t[3].size();
  endfunction
  localparam int C = copies();
  localparam int B = by_value();
  localparam int R = rows();
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		name string
		want int64
	}{{"C", 700}, {"B", 6 + 4*300000}, {"R", 300003}} {
		sym, _ := top.Own(tc.name)
		v, ds := m.ParamValue(sym, nil)
		if got, _ := v.Int64(); len(ds) != 0 || got != tc.want {
			t.Errorf("%s = %v %v, want %d", tc.name, v, ds, tc.want)
		}
	}
}

// A comparison charged by its pairs stops where the step budget runs out,
// with the step limit reported, even when nothing after it would look at the
// budget: X and Y repeat blocks of 64 and 63 elements, no pair of which
// differs under "==" (each 'x gives 'x), so all 4032 pairs are walked unless
// the budget stops the walk. Each parameter is its own evaluation.
func TestCompareStopsAtStepLimit(t *testing.T) {
	m, c := model(t, `module top;
  localparam logic X [4032] = '{63{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 'x}};
  localparam logic Y [4032] = '{64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 'x}};
  localparam logic E = (X == Y);
  localparam logic F = (X == Y) ^ 1;
endmodule`)
	top := defScope(t, m, c, "top")
	for _, name := range []string{"E", "F"} {
		sym, _ := top.Own(name)
		if _, ds := m.ParamValue(sym, &Env{MaxSteps: 1000}); len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit {
			t.Errorf("%s: want the step limit once, got %v", name, ds)
		}
		if v, ds := m.ParamValue(sym, &Env{MaxSteps: 10000}); len(ds) != 0 || v.Int.String() == "" {
			t.Errorf("%s in 10000 steps = %v %v", name, v, ds)
		}
	}
}

// A comparison of more than 2^20 elements is charged even against a plain
// side. Such a plain value cannot be built within the step budget (a queue
// grown by push_back to that size runs out of steps), so it is given to the
// evaluation directly, as the value of Q.
func TestLargePlainCompareCountsSteps(t *testing.T) {
	m, c := model(t, `module top;
  localparam int Q [$] = '{1};
  localparam int R [$] = '{(2**20 + 8){1}};
  localparam bit E = Q == R;
endmodule`)
	top := defScope(t, m, c, "top")
	q, _ := top.Own("Q")
	e, _ := top.Own("E")
	plain := Const{Kind: ConstArray, Elems: make([]Const, 1<<20+8)}
	for i := range plain.Elems {
		plain.Elems[i] = ic(1)
	}
	for _, tc := range []struct {
		steps int
		limit bool
	}{{500000, true}, {3000000, false}} {
		env := &Env{MaxSteps: tc.steps}
		env.cache = map[*Symbol]Const{q: plain}
		env.active = map[*Symbol]bool{}
		v, ds := m.ParamValue(e, env)
		if tc.limit && (len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit) {
			t.Errorf("in %d steps: want the step limit, got %v", tc.steps, ds)
		}
		if got, _ := v.Int64(); !tc.limit && (len(ds) != 0 || got != 1) {
			t.Errorf("in %d steps: E = %v %v", tc.steps, v, ds)
		}
	}
}

// Many literals in a row are joined once: the bytes this allocates grow with
// the items, not with their square. A pattern whose default is a call is
// evaluated per element and gives such a row, and evaluating it costs as
// much per element at 4096 elements as at 16384.
func TestLiteralJoinIsLinear(t *testing.T) {
	bytes := func(f func()) uint64 {
		var m0, m1 runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m0)
		f()
		runtime.ReadMemStats(&m1)
		return m1.TotalAlloc - m0.TotalAlloc
	}
	join := func(n int) uint64 {
		segs := make([]seg, n)
		for i := range segs {
			segs[i] = seg{[]Const{ic(int64(i))}, 1}
		}
		return bytes(func() { normalizeSegs(segs) })
	}
	if j1, j2 := join(4096), join(16384); j2 > 8*j1 {
		t.Errorf("joining 4096 literals allocates %d bytes, 16384 literals %d", j1, j2)
	}
	fill := func(n int) uint64 {
		m, c := model(t, fmt.Sprintf(`module top;
  function automatic int f(int x); return x + 1; endfunction
  localparam int P [%d] = '{default: f(1)};
endmodule`, n))
		top := defScope(t, m, c, "top")
		p, _ := top.Own("P")
		var v Const
		var ds []diag.Diagnostic
		got := bytes(func() { v, ds = m.ParamValue(p, nil) })
		if len(ds) != 0 || v.Len() != n || v.Elem(n-1).String() != "32'sh00000002" {
			t.Fatalf("P[%d] = %v %v", n, v.Elem(n-1), ds)
		}
		if len(v.Runs()) != 1 {
			t.Errorf("P[%d] has runs %v, want one", n, v.Runs())
		}
		return got
	}
	if f1, f2 := fill(4096), fill(16384); f2 > 8*f1 {
		t.Errorf("'{default: f(1)} allocates %d bytes at 4096 elements, %d at 16384", f1, f2)
	}
}

// A table of more than 2^20 values is shown by runs all the way down: 4096
// rows each different, each one value given 4096 times, show in a text the
// size of what is stored, not of the 2^24 values.
func TestDistinctRowsShownByRuns(t *testing.T) {
	m, c := model(t, `module top;
  localparam int N = 4096;
  typedef int tab_t [N][N];
  function automatic tab_t rows();
    tab_t t;
    for (int i = 0; i < N; i++) t[i] = '{default: i};
    return t;
  endfunction
  localparam tab_t K = rows();
endmodule`)
	top := defScope(t, m, c, "top")
	k, _ := top.Own("K")
	v, ds := m.ParamValue(k, nil)
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	if got := v.Elem(4095).Elem(7).String(); got != "32'sh00000fff" {
		t.Errorf("K[4095][7] = %s", got)
	}
	s := v.String()
	if len(s) > 1<<18 {
		t.Errorf("K shows in %d bytes: %.120s", len(s), s)
	}
	if !strings.HasPrefix(s, "'{'{4096{32'sh00000000}}, '{4096{32'sh00000001}}") {
		t.Errorf("K shows as %.120s", s)
	}
	// The same value made another way shows alike.
	plain := make([]Const, 4096)
	for i := range plain {
		plain[i] = fillConst(ic(int64(i)), 4096)
	}
	if other := (Const{Kind: ConstArray, Elems: plain}); other.String() != s {
		t.Errorf("a plain array of the same rows shows as %.120s", other.String())
	}
}
