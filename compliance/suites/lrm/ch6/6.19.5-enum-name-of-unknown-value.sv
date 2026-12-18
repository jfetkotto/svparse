// lrm: 6.19.5.6
// expect: pass
// name() gives an empty string for a value that is not a member.
module m;
  typedef enum { A, B } e_t;
  e_t e = e_t'(7);
  string s;
  initial s = e.name();
endmodule
