// lrm: 14.3
// expect: error
// kind: syntax
// error-line: 7
module m;
  logic a;
  clocking cb; input a; endclocking
endmodule
