// lrm: 7.4.6
// expect: error
// kind: semantic
// error-line: 8
// Arithmetic does not apply to an unpacked array.
module m;
  int a [4], b [4], c [4];
  initial c = a + b;
endmodule
