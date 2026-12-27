// lrm: 6.19 3.13
// expect: error
// kind: semantic
// error-line: 6 7
// Both are declared in the scope of the module.
module m (input enum {A, B} p);
  int A;
  logic o;
  assign o = p == B;
endmodule
