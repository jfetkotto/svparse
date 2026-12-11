// lrm: A.6.1 A.6.2 A.6.3
// expect: pass
module m;
  wire a, b, c;
  logic v, w, w2, w3, w4;
  assign a = b;
  assign #1 a = b, c = b;
  assign (strong0, weak1) a = b;
  alias a = b = c;
  initial v = 1;
  always @(v) w = v;
  always_comb w2 = v;
  always_ff @(v) w3 <= v;
  always_latch if (v) w4 = 1;
  final $display();
  initial begin end
  initial begin : n end : n
  initial fork join
  initial fork join_any
  initial fork join_none
  initial fork : f join : f
  initial begin int x; x = 1; end
endmodule
