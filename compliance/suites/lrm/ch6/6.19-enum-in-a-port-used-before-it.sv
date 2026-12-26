// lrm: 6.19 6.5
// expect: error
// kind: semantic
// error-line: 6
// A name can be used only after its declaration, in a header too.
module m (input logic [B:0] d, input enum {A = 1, B} p);
  logic o;
  assign o = ^d & (p == A);
endmodule
