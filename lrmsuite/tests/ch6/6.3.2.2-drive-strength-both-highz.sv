// lrm: 6.3.2.2 28.11
// expect: error
// kind: syntax
// error-line: 8
// Neither of the pair may be highz when the other is.
module m;
  logic a;
  wire (highz0, highz1) w = a;
endmodule
