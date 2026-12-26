// lrm: 6.16 11.4.12.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  string t = "ab";
  initial t = {1'bx{t}};
endmodule
