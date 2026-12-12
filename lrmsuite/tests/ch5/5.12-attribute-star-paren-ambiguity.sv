// lrm: 5.12
// expect: pass
// "(*)" in an event expression is a wildcard, not an attribute start, and
// "( *" with a space is an expression in parentheses.
module m;
  logic a, b, c;
  always @(*) c = a & b;
  always @ (*) c = a | b;
  initial c = (a) * (b);
endmodule
