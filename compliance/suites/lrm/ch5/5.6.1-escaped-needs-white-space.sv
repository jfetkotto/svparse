// lrm: 5.6.1
// expect: error
// kind: syntax
// error-line: 8 9
// The identifier ends only at white space, so the ";" belongs to it and the
// declaration has no terminator.
module m;
  wire \a;
endmodule
