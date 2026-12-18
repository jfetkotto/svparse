// lrm: 16.4
// expect: error
// kind: syntax
// error-line: 7
module m;
  logic a;
  initial assert #1 (a);
endmodule
