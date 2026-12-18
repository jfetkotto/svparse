// lrm: 6.5 10.3.2
// expect: error
// kind: semantic
// error-line: 9
// A variable can have only one continuous assignment.
module m;
  logic a, b, v;
  assign v = a;
  assign v = b;
endmodule
