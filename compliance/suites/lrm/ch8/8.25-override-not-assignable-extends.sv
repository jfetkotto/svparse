// lrm: 8.25 6.20.2 8.13
// expect: error
// kind: semantic
// error-line: 10
// A class parameter value written in an extends clause is held to the same
// rule (6.20.2): a string is not assignable to an int.
module m;
  class C #(int P = 0); int v = P; endclass
  localparam string S = "s";
  class D extends C #(S); endclass
  D d;
endmodule
