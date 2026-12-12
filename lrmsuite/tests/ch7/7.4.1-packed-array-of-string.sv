// lrm: 7.4.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  typedef string s_t;
  s_t [3:0] a;
endmodule
