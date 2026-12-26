// lrm: 6.19 6.20.4
// expect: error
// kind: semantic
// error-line: 9
// No instance can change a localparam, so the values are what they are written
// to be, and the enum is wrong though nothing instantiates its module.
module m #(parameter int w) ();
  localparam int N = 1;
  typedef enum {A = N, B = 1} e;
  e x;
endmodule
module top;
endmodule
