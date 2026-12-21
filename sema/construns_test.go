package sema

import (
	"fmt"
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
	if got := nested.String(); !strings.HasPrefix(got, "'{1024{'{32'sh00000003, ") || len(got) > 50000 {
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
endmodule`)
	top := defScope(t, m, c, "top")
	for _, name := range []string{"S", "Q"} {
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
