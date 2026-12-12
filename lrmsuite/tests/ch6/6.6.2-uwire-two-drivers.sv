// lrm: 6.6.2
// expect: error
// kind: semantic
// error-line: 10
// A uwire net with more than one driver is an error.
module m;
  logic a, b;
  uwire w;
  assign w = a;
  assign w = b;
endmodule
