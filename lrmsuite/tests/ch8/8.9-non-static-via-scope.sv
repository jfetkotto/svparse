// lrm: 8.9 8.23
// expect: error
// kind: semantic
// error-line: 8
// A non-static property cannot be named through the class.
module m;
  class C; int n; endclass
  initial C::n = 4;
endmodule
