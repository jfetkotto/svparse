// lrm: 6.3.2.2 28.11
// expect: error
// kind: syntax
// error-line: 8
// Both strengths are for the value 1.
module m;
  logic a;
  wire (strong1, weak1) w = a;
endmodule
