// lrm: 11.11
// expect: error
// kind: syntax
// error-line: 7
module m;
  logic a;
  initial #(1:2) a = 1;
endmodule
