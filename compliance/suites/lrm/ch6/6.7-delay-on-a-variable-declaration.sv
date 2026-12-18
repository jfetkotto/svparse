// lrm: 6.7
// expect: error
// kind: semantic
// error-line: 8
// A delay is given to a net, not to a variable of an ordinary type.
module m;
  typedef int word_t;
  word_t #3 v;
endmodule
