// lrm: 7.12.3
// expect: error
// kind: semantic
// error-line: 9
// A reduction needs elements it can add or combine.
module m;
  string s [] = '{"a", "b"};
  string r;
  initial r = s.sum();
endmodule
