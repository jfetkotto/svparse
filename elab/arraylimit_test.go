package elab

import (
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

// A constant aggregate is held a value per element, so one of more than
// maxConstElems values is not evaluated: a limit of this tool, reported citing
// no clause, at once rather than after building it.
func TestConstantArrayOverTheEvaluationLimit(t *testing.T) {
	for name, decl := range map[string]string{
		"default":     "localparam logic [7:0] P [16777216] = '{default: 8'h5};",
		"replication": "localparam logic [7:0] P [16777216] = '{16777216{8'h5}};",
		"nested":      "typedef struct { logic [7:0] m [4096]; } s_t; localparam s_t P [4096] = '{default: '{default: 8'h1}};",
		"function":    "function automatic int f(); logic [7:0] t [16777216]; t[0] = 1; return t[0]; endfunction localparam int P = f();",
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
