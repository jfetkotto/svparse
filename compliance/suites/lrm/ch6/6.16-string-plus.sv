// lrm: 6.16 11.3
// expect: error
// kind: semantic
// error-line: 8
// "+" is not defined for strings; use concatenation.
module m;
  string a = "ab", b = "cd", c;
  initial c = a + b;
endmodule
