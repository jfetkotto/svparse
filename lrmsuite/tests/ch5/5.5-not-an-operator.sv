// lrm: 5.5
// expect: error
// kind: syntax
// error-line: 8
// "<=>" is not an operator.
module m;
  logic a, b, c;
  assign c = a <=> b;
endmodule
