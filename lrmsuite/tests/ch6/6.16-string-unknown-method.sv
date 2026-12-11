// lrm: 6.16
// expect: error
// kind: semantic
module m;
  string s = "abc";
  int n;
  initial n = s.length();
endmodule
