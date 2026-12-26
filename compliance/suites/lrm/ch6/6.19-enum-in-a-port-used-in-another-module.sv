// lrm: 6.19 23.9
// expect: error
// kind: semantic
// error-line: 9
// The names stay in the module whose header declares them.
module m (input enum {A, B} p);
endmodule
module top;
  localparam int x = B;
  m u (.p());
endmodule
