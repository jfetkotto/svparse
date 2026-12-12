// lrm: 6.16.2
// expect: error
// kind: semantic
// error-line: 8
// putc takes an index and a byte.
module m;
  string s = "abc";
  initial s.putc(0);
endmodule
