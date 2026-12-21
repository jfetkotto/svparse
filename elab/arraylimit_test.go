package elab

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// LRM 7.4.2 lets a tool limit the size of an array, but asks for at least 2^24
// elements. An array that size is modelled: its uses are checked as any
// other's.
func TestUnpackedArrayOf2Pow24Elements(t *testing.T) {
	_, ds := elaborate(t, `module top;
  logic [7:0] mem [0:16777215];
  logic [7:0] grid [4096][4096];
  int i;
  string s;
  localparam int B = $bits(mem);
  if (B != 134217728) $error("bits");
  initial begin
    s = mem[5];
    i = mem;
    grid[1][2] = 0;
  end
endmodule
`, Options{CheckAssignments: true})
	if len(ds) != 2 || ds[0].Code != diag.CodeCastRequired || ds[1].Code != diag.CodeIncompatibleTypes {
		t.Fatalf("want the cast and the array assignment reported, got %v", ds)
	}
}

// A dimension over the limit is a limit of this tool, not a rule: it is
// reported, citing no clause, wherever it is declared and with the sizes the
// instance gives, and the rest of the design is still checked.
func TestArrayOverTheLimitReported(t *testing.T) {
	for name, tc := range map[string]struct{ decl, use string }{
		"size":             {"logic [7:0] a [16777217];", "a[0] = 0;"},
		"range":            {"logic [7:0] a [0:16777216];", "a[0] = 0;"},
		"bound":            {"logic [7:0] a [4294967296:4294967297];", "a[4294967296] = 0;"},
		"vector":           {"logic [1048576:0] a;", "a = 0;"},
		"parameter size":   {"localparam int N = 1 << 25; logic [7:0] a [N];", "a[0] = 0;"},
		"typedef":          {"typedef logic [7:0] t [16777217]; t a;", "a[0] = 0;"},
		"struct member":    {"typedef struct { logic [7:0] m [16777217]; } s_t; s_t a;", "a.m[0] = 0;"},
		"function local":   {"function automatic int f(); logic [7:0] a [16777217]; a[0] = 0; return 0; endfunction", "void'(f());"},
		"class property":   {"class C; logic [7:0] a [16777217]; endclass C h;", "h = null;"},
		"localparam array": {"localparam logic [7:0] a [16777217] = '{default: 0};", "$display(a[0]);"},
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := elaborate(t, "module top;\n  "+tc.decl+"\n  string s;\n  initial begin "+tc.use+" s = 5'b1; end\nendmodule\n", Options{CheckAssignments: true})
			limit, cast := 0, 0
			for _, d := range ds {
				switch {
				case d.Code == diag.CodeInvalidType && d.Clause == "" && d.Range.Line == 1:
					limit++
				case d.Code == diag.CodeCastRequired && d.Range.Line == 3:
					cast++
				default:
					t.Errorf("unexpected %v", d)
				}
			}
			if limit != 1 || cast != 1 {
				t.Errorf("want the limit and the unrelated cast reported once each, got %v", ds)
			}
		})
	}
}

// The limit applies to each instance with the size its parameters give.
func TestArrayLimitPerInstance(t *testing.T) {
	_, ds := elaborate(t, `module c #(parameter int N = 4) ();
  logic [7:0] x [N];
  initial x[0] = 0;
endmodule
module top;
  c #(16777216) fits ();
  c #(16777217) over ();
endmodule
`, Options{CheckAssignments: true})
	if len(ds) != 1 || ds[0].Clause != "" || !strings.Contains(ds[0].Message, "16777217") {
		t.Fatalf("want one limit for the instance over it, got %v", ds)
	}
}

// A constant aggregate of more than maxConstElems values (2^24, counting
// through nested arrays and structs) is not evaluated: a limit of this tool,
// reported citing no clause, at once rather than after building it.
func TestConstantArrayOverTheEvaluationLimit(t *testing.T) {
	for name, decl := range map[string]string{
		"default":     "localparam logic [7:0] P [4097][4096] = '{default: 8'h5};",
		"replication": "localparam logic [7:0] P [4097][4096] = '{4097{'{4096{8'h5}}}};",
		"nested":      "typedef struct { logic [7:0] m [4096]; } s_t; localparam s_t P [4097] = '{default: '{default: 8'h1}};",
		"function":    "function automatic int f(); logic [7:0] t [4097][4096]; t[0][0] = 1; return t[0][0]; endfunction localparam int P = f();",
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := elaborate(t, "module top;\n  "+decl+"\nendmodule\n", Options{})
			if len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit || ds[0].Clause != "" {
				t.Fatalf("want one constant-limit, got %v", ds)
			}
		})
	}
}

// A bit-stream cast between arrays of 2^24 bytes is legal (LRM 6.24.3): the
// count of their bits, 2^27, is more than any vector svparse holds, but it is
// only counted, as $bits counts it (LRM 20.6.2).
func TestBitStreamCastOf2Pow24Bytes(t *testing.T) {
	mustElab(t, `module top;
  typedef byte unsigned b_t [16777216];
  typedef bit [7:0] c_t [16777216];
  b_t x;
  c_t y;
  initial begin x[0] = 1; y = c_t'(x); end
  if ($bits(b_t) != 134217728) $error("bits");
endmodule
`, Options{CheckAssignments: true})
}

// An override that was given but is over a limit of this tool has no value,
// and the limit is the one report of it: the parameter is not also missing
// one (LRM 6.20.1), with a default or without, and its default is not used
// instead. A parameter computed from it has no value for the same reason.
func TestOverrideOverALimitIsNotMissing(t *testing.T) {
	for name, src := range map[string]string{
		"no default": `module c #(parameter int N = 2, parameter logic [7:0] P [N][4096]) ();
  initial $display(P[0][0]);
endmodule
module top;
  c #(.N(4097), .P('{default: 8'h1})) u ();
endmodule
`,
		"default": `module c #(parameter int N = 2, parameter logic [7:0] P [N][4096] = '{default: 8'h2}) ();
  initial $display(P[0][0]);
endmodule
module top;
  c #(.N(4097), .P('{default: 8'h1})) u ();
endmodule
`,
		"dependent": `module top;
  typedef bit [7:0] c_t [131073];
  localparam bit [1048583:0] V = '0;
  localparam c_t Z = c_t'(V);
  initial $display(Z[0]);
endmodule
`,
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := elaborate(t, src, Options{CheckAssignments: true})
			if len(ds) != 1 || ds[0].Clause != "" {
				t.Fatalf("want the limit reported alone, got %v", ds)
			}
		})
	}
}

// $bits of a type of more than 2^31-1 bits is legal (LRM 20.6.2) but more
// than the int it returns: a limit of this tool, citing no clause.
func TestBitsOverInt32IsALimit(t *testing.T) {
	_, ds := elaborate(t, `module top;
  logic [127:0] a [16777216];
  localparam int B = $bits(a);
  initial begin a[0] = 0; $display(B); end
endmodule
`, Options{CheckAssignments: true})
	if len(ds) != 1 || ds[0].Code != diag.CodeBitsLimit || ds[0].Clause != "" || ds[0].Range.Line != 2 {
		t.Fatalf("want one constant-limit at $bits, got %v", ds)
	}
}

// A packed dimension's limit is in bits.
func TestPackedLimitSaysBits(t *testing.T) {
	_, ds := elaborate(t, "module top;\n  logic [1048576:0] a;\n  initial a = 0;\nendmodule\n", Options{CheckAssignments: true})
	if len(ds) != 1 || !strings.Contains(ds[0].Message, "bits") {
		t.Fatalf("want the limit in bits, got %v", ds)
	}
}

// An unpacked array, struct or union of more than 2^31-1 bytes, counting each
// element's bits (a string or handle counts one), is more than svparse
// allows (as slang's limit): reported
// at the dimension or the aggregate that passes it, citing no clause, while
// the rest of the design is still checked. Each dimension being within
// maxElems, a product over it is allowed: slang's corpus declares
// logic [255:0] [2048][128][128].
func TestObjectSizeLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		decl, use string
		limit     bool
	}{
		"array":           {"logic [7:0] a [16777216][128];", "a[0][0] = 0;", true},
		"2-state":         {"bit a [16777216][1024];", "a[0][0] = 0;", true},
		"string elements": {"string a [16777216][1024];", "a[0][0] = \"\";", true},
		"typedef":         {"typedef logic [7:0] r_t [16777216]; r_t a [256];", "a[0][0] = 0;", true},
		"struct":          {"typedef struct { logic [7:0] m [16777216][64]; logic [7:0] n [16777216][64]; } s_t; s_t a;", "a.m[0][0] = 0;", true},
		"inline struct":   {"struct { logic [7:0] m [16777216][64]; logic [7:0] n [16777216][64]; } a;", "a.m[0][0] = 0;", true},
		"array of struct": {"typedef struct { logic [7:0] m [16777216]; } s_t; s_t a [128];", "a[0].m[0] = 0;", true},
		"just under":      {"logic [7:0] a [16777216][127];", "a[0][0] = 0;", false},
		"2-state under":   {"bit a [16777216][1023];", "a[0][0] = 0;", false},
		"slang corpus":    {"logic [255:0] a [2048][128][128];", "a[0][0][0] = 0;", false},
		"union":           {"typedef union { logic [7:0] m [16777216][64]; logic [7:0] n [16777216][64]; } u_t; u_t a;", "a.m[0][0] = 0;", false},
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := elaborate(t, "module top;\n  "+tc.decl+"\n  string s;\n  initial begin "+tc.use+" s = 5'b1; end\nendmodule\n", Options{CheckAssignments: true})
			limit, cast := 0, 0
			for _, d := range ds {
				switch {
				case d.Code == diag.CodeInvalidType && d.Clause == "" && d.Range.Line == 1 && strings.Contains(d.Message, "bytes"):
					limit++
				case d.Code == diag.CodeCastRequired && d.Range.Line == 3:
					cast++
				default:
					t.Errorf("unexpected %v", d)
				}
			}
			if want := map[bool]int{true: 1}[tc.limit]; limit != want || cast != 1 {
				t.Errorf("want %d limit and the unrelated cast, got %v", want, ds)
			}
		})
	}
}

// A struct whose members are one type used twice, nested forty times, is
// sized once per type: walking it member by member would take 2^40 steps.
// It passes 2^31-1 bytes at t34 (2^34 bits), where slang reports it too.
func TestObjectSizeOfSharedMembers(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("module top;\n  typedef struct { bit a; bit b; } t1;\n")
	for i := 2; i <= 40; i++ {
		fmt.Fprintf(&sb, "  typedef struct { t%d a; t%d b; } t%d;\n", i-1, i-1, i)
	}
	sb.WriteString("  t40 v;\n  t30 w;\n  initial begin v = v; w = w; end\nendmodule\n")
	_, ds := elaborate(t, sb.String(), Options{CheckAssignments: true})
	if len(ds) != 1 || ds[0].Clause != "" || ds[0].Range.Line != 34 {
		t.Fatalf("want t34 reported alone, got %v", ds)
	}
}

// A constant over the values svparse evaluates is reported once, where it is
// declared: its uses have no value because of that limit, not because they
// are not constant (LRM 11.5.1), and say nothing more.
func TestConstantOverTheLimitQuietAtUses(t *testing.T) {
	for name, decl := range map[string]string{
		"nested": "localparam logic [7:0] P [4097][4096] = '{default: '{default: 8'd7}};",
		"int":    "localparam int P [2**12+1][2**12] = '{default: 7};",
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := elaborate(t, `module m(output int q);
  `+decl+`
  if (P[3][0] != 7) $error("P");
  localparam int Q = P[1][1] + 1;
  function automatic int f(); return P[2][2]; endfunction
  localparam int R = f();
  initial q = P[1][1] + Q + R;
endmodule
`, Options{CheckAssignments: true})
			if len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit || ds[0].Range.Line != 1 {
				t.Fatalf("want the limit alone, at its declaration, got %v", ds)
			}
		})
	}
}

// A struct or union over the size limit is reported at its keyword, not at
// its name or closing brace.
func TestObjectSizeLimitAtTheKeyword(t *testing.T) {
	_, ds := elaborate(t, `module m(output int q);
  typedef struct { logic [255:0] a [2**24]; logic [255:0] b [2**24]; logic [255:0] c [2**24]; logic [255:0] d [2**24]; logic [255:0] e [2**24]; } s_t;
  s_t s;
  initial q = s.a[0][0];
endmodule
`, Options{CheckAssignments: true})
	if len(ds) != 1 || ds[0].Range.Line != 1 || ds[0].Range.Character != 10 || ds[0].Range.EndCharacter != 16 {
		t.Fatalf("want the struct reported at its keyword, got %+v", ds)
	}
}

// A constant over the values svparse evaluates silences only what it causes:
// a name beside it that is not a constant is still reported (LRM 11.2.1), as
// it would be if the constant had a value.
func TestConstantOverTheLimitOtherFaults(t *testing.T) {
	_, ds := elaborate(t, `interface ifc; localparam int P [4097][4096] = '{default: 1}; endinterface
module m(ifc i, input int x, output int o);
  localparam int P [4096][4097] = '{default: 3};
  localparam int Q = P[x][0];
  localparam int R = P[1][0] + x;
  localparam int S = P[x + 1][0] + P[2][0];
  if (1) begin : g
    localparam int L = P[x][0];
    initial o = L;
  end
  localparam bit A = P[0][0] inside {x, [1:x]};
  localparam int V = i.P[x][0];
  localparam bit B = 3 inside {P[0][0], x};
  localparam bit C = 3 inside {P[0][0], [x:4]};
  initial o = Q + R + S + A + V + B + C;
endmodule
module top(input int x, output int o); ifc i(); m u(i, x, o); endmodule
`, Options{CheckAssignments: true})
	limit, notConst := 0, map[int]int{}
	for _, d := range ds {
		switch {
		case d.Code == diag.CodeConstantLimit && (d.Range.Line == 0 || d.Range.Line == 2):
			limit++
		case d.Code == diag.CodeNotConstant && d.Clause == "11.2.1" && strings.Contains(d.Message, `"x"`):
			notConst[d.Range.Line]++
		default:
			t.Errorf("unexpected %v", d)
		}
	}
	if limit != 2 || notConst[3] != 1 || notConst[4] != 1 || notConst[5] != 1 || notConst[7] != 1 || notConst[10] != 2 || notConst[11] != 1 || notConst[12] != 1 || notConst[13] != 1 {
		t.Fatalf("want the limit and x on each use, got %v", ds)
	}
}

// An expression with an operand refused for its size is refused too, quietly,
// whatever the operand's place: what need not be a constant is not reported
// (the argument of a type or array query, LRM 20.6, 20.7, a class parameter
// through "::", a parameter through an interface port), nor is anything that
// only wanted the refused value (an "inside" range, LRM 11.4.13, a select, a
// cast, a call's argument), in a generate block or through an interface
// port too.
func TestConstantOverTheLimitLegalOperands(t *testing.T) {
	_, ds := elaborate(t, `interface ifc; localparam int W = 3; localparam int P [4097][4096] = '{default: 1}; endinterface
class C #(parameter int K = 2); endclass
module m(ifc i, output int q);
  localparam int P [4097][4096] = '{default: 1};
  logic [7:0] v;
  localparam int Q = P[0][0] + $bits(v);
  localparam int R = P[$left(v)][0];
  localparam int S = P[0][0] + $size(v) + $high(v) + $low(v) + $right(v) + $increment(v) + $dimensions(v) + $unpacked_dimensions(v) + $isunbounded(Q) + $bits(logic [3:0]);
  localparam int T = P[0][0] + C#(4)::K + i.W;
  localparam bit A = P[0][0] inside {[1:2]};
  localparam bit B = P[0][0] inside {1, [1:$]};
  localparam int U = (P[0][0] == 1 ? 3 : 4) + 4'(P[0][0]) + f(.a(P[0][0])) + {P[0][0], P[1][0]} + {2{P[0][0]}} + i.P[0][0] + i.W + i.P[1][0];
  localparam int E [2] = P[0][0:1];
  localparam int L2 [2] = '{P[0][0], P[1][0]};
  function automatic int f(int a); return a; endfunction
  if (1) begin : g
    localparam int L = P[1][0];
    initial q = L;
  end
  for (genvar k = 0; k < 2; k++) begin : f
    localparam int L = P[k][0];
    initial v[k] = L[0];
  end
  initial q = Q + R + S + T + v + A + B + U + E[0] + L2[0];
endmodule
module top(output int q); ifc i(); m u(i, q); endmodule
`, Options{CheckAssignments: true})
	lines := map[int]bool{}
	for _, d := range ds {
		if d.Code != diag.CodeConstantLimit {
			t.Errorf("unexpected %v", d)
		}
		lines[d.Range.Line] = true
	}
	if len(ds) != 2 || !lines[0] || !lines[3] {
		t.Fatalf("want the limit alone, at the two declarations, got %v", ds)
	}
}

// $bits past an int is reported wherever it is called, not only in a
// constant expression, as the same limit of this tool.
func TestBitsOverInt32OutsideConstants(t *testing.T) {
	_, ds := elaborate(t, `module top(output int q);
  logic [511:0] big [2**24];
  assign q = $bits(big);
  initial if ($bits(big) > 0) big[0] = 0;
endmodule
`, Options{CheckAssignments: true})
	lines := map[int]int{}
	for _, d := range ds {
		if d.Code != diag.CodeBitsLimit || d.Clause != "" {
			t.Errorf("unexpected %v", d)
		}
		lines[d.Range.Line]++
	}
	if len(ds) != 2 || lines[2] != 1 || lines[3] != 1 {
		t.Fatalf("want $bits reported on lines 3 and 4, got %v", ds)
	}
}

// Only an error leaves a parameter's override without a value.
func TestOverrideFailsOnlyOnAnError(t *testing.T) {
	warn := diag.Diagnostic{Severity: diag.Warning}
	if hasErrors([]diag.Diagnostic{warn}) || hasErrors(nil) {
		t.Error("a warning is not an error")
	}
	if !hasErrors([]diag.Diagnostic{warn, {Severity: diag.Error}}) {
		t.Error("an error is")
	}
}

// A constant of a class with parameters has the size and value its
// specialization gives it (LRM 8.25.1): one over the limit is refused as a
// module's is, at its declaration, and its uses are quiet.
func TestClassConstantOverTheLimit(t *testing.T) {
	_, ds := elaborate(t, `class C #(parameter int N = 2); localparam int P [N][4096] = '{default: 7}; endclass
module m(output int q);
  localparam int Q = C#(4097)::P[0][0] + 1;
  localparam int R = C#(4)::P[3][1] + 1;
  if (R != 8) $error("R");
  initial q = Q + R;
endmodule
`, Options{CheckAssignments: true})
	if len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit || ds[0].Range.Line != 0 {
		t.Fatalf("want the limit alone, at the class's constant, got %v", ds)
	}
}

// The step limit of a constant function is reported once, where it trips,
// however many expressions of the body use the parameter it left without a
// value: only the $bits limit is reported from the body's expressions.
func TestStepLimitReportedOnce(t *testing.T) {
	_, ds := elaborate(t, `module m;
  function automatic logic [7:0] f(); int i = 0; while (1) i++; return 8'(i); endfunction
  localparam int Y = f();
  logic [Y:0] b;
  initial $display(b);
  initial b = Y;
endmodule
`, Options{CheckAssignments: true, MaxSteps: 10000})
	if len(ds) != 1 || ds[0].Code != diag.CodeConstantLimit || ds[0].Range.Line != 1 {
		t.Fatalf("want the step limit once, got %v", ds)
	}
}

// $bits past an integer in a port connection is reported too, named or
// positional: nothing evaluates a connection either.
func TestBitsOverInt32InPortConnections(t *testing.T) {
	_, ds := elaborate(t, `module sub(input int a); initial $display(a); endmodule
module top;
  typedef logic [1023:0] w_t;
  typedef w_t big_t [2**22];
  big_t big;
  sub u(.a($bits(big)));
  sub u2($bits(big));
  initial big[0] = 0;
endmodule
`, Options{CheckAssignments: true})
	lines := map[int]int{}
	for _, d := range ds {
		if d.Code != diag.CodeBitsLimit || d.Clause != "" {
			t.Errorf("unexpected %v", d)
		}
		lines[d.Range.Line]++
	}
	if len(ds) != 2 || lines[5] != 1 || lines[6] != 1 {
		t.Fatalf("want $bits reported at both connections, got %v", ds)
	}
}

// $bits past an integer is reported where the call is bound, so also as the
// width of a cast and as the argument of a task, which nothing evaluates.
func TestBitsOverInt32InCastsAndTaskCalls(t *testing.T) {
	_, ds := elaborate(t, `module top(output int q);
  logic [1023:0] big [2**22];
  int x;
  task automatic tk(int v); endtask
  initial x = ($bits(big))'(1);
  assign q = ($bits(big))'(x);
  initial x = 1 + ($bits(big))'(x);
  initial tk($bits(big));
  initial big[0] = 0;
endmodule
`, Options{CheckAssignments: true})
	lines := map[int]int{}
	for _, d := range ds {
		if d.Code != diag.CodeBitsLimit || d.Clause != "" {
			t.Errorf("unexpected %v", d)
		}
		lines[d.Range.Line]++
	}
	if len(ds) != 4 || lines[4] != 1 || lines[5] != 1 || lines[6] != 1 || lines[7] != 1 {
		t.Fatalf("want $bits reported once on each of lines 5 to 8, got %v", ds)
	}
}
