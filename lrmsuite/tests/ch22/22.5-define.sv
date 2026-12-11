// lrm: 22.5 22.5.1 22.5.2 22.5.3
// expect: pass
`define W 8
`define ADD(a, b) ((a) + (b))
`define DEF(a, b = 2) (a + b)
`define MULTI(x) \
  (x + \
   1)
`define EMPTY
`define STR(x) `"x`"
`define CAT(a, b) a``b
`define QUOTE `"hello`"
module m;
  logic [`W-1:0] v;
  localparam int n = `ADD(1, 2);
  localparam int d = `DEF(1);
  localparam int e = `DEF(1, 5);
  localparam int ml = `MULTI(3);
  string s = `STR(abc);
  int `CAT(x, y);
  `EMPTY
  if ($bits(v) != 8) $error("W");
  if (n != 3 || d != 3 || e != 6 || ml != 4) $error("macros");
endmodule
`undef W
`undefineall
