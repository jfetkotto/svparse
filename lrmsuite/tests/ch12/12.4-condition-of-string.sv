// lrm: 12.4
// expect: error
// kind: semantic
// A condition is an expression evaluated as true or false; an aggregate is not.
module m;
  struct { int a; } s; int a;
  initial if (s) a = 1;
endmodule
