// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 6
module m #(parameter int N = 8);
  typedef enum bit [N-1:0] {C = 15, D} f_t; f_t f;
endmodule
module top;
  m #(.N(4)) u ();
endmodule
