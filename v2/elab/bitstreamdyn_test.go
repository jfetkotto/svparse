package elab

import (
	"strings"
	"testing"
)

// Strings, dynamic arrays, queues and classes in bit-stream casts (LRM 6.24.3).
func TestBitStreamCastDynamic(t *testing.T) {
	d := mustElab(t, `module top;
  typedef byte bytes_t [3];
  typedef byte q_t [$];
  typedef shortint dyn_t [];
  typedef struct { byte len; byte payload [$]; byte sum; } pkt_t;
  typedef struct { byte a; shortint b; } s_t;
  class C; byte x; shortint y; function new(); x = 8'h11; y = 16'h2233; endfunction endclass
  typedef bit [23:0] w_t;
  localparam bytes_t A = bytes_t'("abc");

  function automatic int fromString(); string s = "hi"; shortint v [1]; typedef shortint one_t [1]; v = one_t'(s); return v[0]; endfunction
  localparam int S = fromString();

  function automatic string toString(); bytes_t b = '{"x", 0, "z"}; return string'(b); endfunction
  localparam string T = toString();

  function automatic int queue(); q_t q = q_t'(32'h01020304); return q.size() * 100 + q[0] * 10 + q[3]; endfunction
  localparam int Q = queue();

  function automatic int packet(); pkt_t p = pkt_t'(40'h02AABBCC07); return p.len * 1000000 + p.payload.size() * 1000 + p.sum; endfunction
  localparam int P = packet();

  function automatic int words(); dyn_t d = dyn_t'(32'h00050006); return d.size() * 100 + d[0] * 10 + d[1]; endfunction
  localparam int W = words();

  function automatic int back(); q_t q = '{1, 2, 3, 4}; return int'(q); endfunction
  localparam int B = back();

  function automatic w_t object(); C c = new(); return w_t'(c); endfunction
  localparam w_t O = object();
endmodule
`, Options{})
	top := d.Find("top")
	for name, want := range map[string]string{
		"A": "'{8'sh61, 8'sh62, 8'sh63}",
		"S": "32'sh00006869",
		"T": `"xz"`,
		"Q": "32'sh0000019e", // 4 elements, first 1, last 4: 414
		"P": "32'sh001e903f", // len 2, 3 payload bytes, sum 7
		"W": "32'sh00000100", // 2 elements, 5 and 6: 256
		"B": "32'sh01020304",
		"O": "24'h112233",
	} {
		if got := paramStr(top, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

// Sizes that cannot match are errors, at compile time where they are known.
func TestBitStreamCastIllegal(t *testing.T) {
	fn := func(decls, body string) string {
		return decls + " function automatic int f(); " + body + " return 0; endfunction localparam int X = f();"
	}
	for name, src := range map[string]struct{ body, want string }{
		"fixed sizes differ": {fn("typedef struct { bit [7:0] a; shortint b; } s_t;", "s_t a; int b = int'(a);"), "cannot cast"},
		"remainder":          {fn("typedef struct { byte a [$]; bit b; } d_t;", "int a; d_t b = d_t'(a);"), "cannot cast"},
		"to associative":     {fn("typedef int aa_t [string];", "int a; aa_t b = aa_t'(a);"), "cannot cast"},
		"local member":       {fn("class C; local int x; endclass", "C c = new(); int n = int'(c);"), "cannot cast"},
		"value too long":     {fn("typedef byte q_t [$];", "q_t q = '{1, 2, 3, 4, 5}; int n = int'(q);"), "cannot cast"},
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := elaborate(t, "module top; "+src.body+" endmodule", Options{})
			for _, d := range ds {
				if strings.Contains(d.Message, src.want) {
					return
				}
			}
			t.Fatalf("diagnostics: %v", ds)
		})
	}
}
