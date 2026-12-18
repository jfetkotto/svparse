// lrm: 6.6.7
// expect: error
// kind: semantic
// error-line: 9
// An unpacked struct is a valid nettype data type only if each of its
// elements is one (6.6.7 d), and a string is not.
module m;
  typedef struct { int i; string s; } s_t;
  nettype s_t snet;
endmodule
