// lrm: 6.7
// expect: pass
// net_declaration: net_type [drive_strength | charge_strength]
// [vectored | scalared] data_type_or_implicit [delay3] ...
module m;
  typedef logic [1:0] pair_t;
  wire scalared logic [3:0] a;
  wire vectored logic [3:0] b, c;
  wire (strong0, pull1) logic [1:0] d = 2'b01;
  wire (strong0, pull1) vectored logic [1:0] e = 2'b10;
  wire scalared pair_t f;
  trireg (small) vectored logic [3:0] g;
  tri1 scalared [15:0] h;
  wire vectored logic signed [3:0] i;
endmodule
