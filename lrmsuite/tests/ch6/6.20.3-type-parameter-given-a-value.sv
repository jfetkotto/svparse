// lrm: 6.20.3
// expect: error
// kind: semantic
// error-line: 9
// A type parameter is overridden by a type, not an expression.
module child #(parameter type T = int) ();
endmodule
module m;
  child #(.T(5 + 5)) c ();
endmodule
