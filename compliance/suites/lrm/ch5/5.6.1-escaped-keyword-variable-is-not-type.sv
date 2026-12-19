// lrm: 5.6.1 6.18
// expect: error
// kind: semantic
// error-line: 9
// "\int " names the variable declared with that name, so used as a type it is
// a variable, not a type; only the plain keyword names the built-in type.
module m;
  logic \int ;
  \int b;
  initial b = 0;
endmodule
