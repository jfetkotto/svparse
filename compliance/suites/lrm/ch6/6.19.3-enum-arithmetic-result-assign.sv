// lrm: 6.19.3 6.19.4
// expect: error
// kind: semantic
// error-line: 9
// "e + 1" is an int, not an enum.
module m;
  typedef enum { A, B, C } e_t;
  e_t e;
  initial e = e + 1;
endmodule
