// lrm: 6.16.1
// expect: error
// kind: semantic
module m;
  string s = "abc";
  int n;
  initial n = s.len(1);
endmodule
