// lrm: 6.19
// expect: pass
// The values are checked against the width the instance gives the base, not the default.
module m #(parameter int N = 4);
  typedef enum bit [N-1:0] {C = 15, D} f_t; f_t f;
endmodule
module top;
  m #(.N(8)) u ();
endmodule
