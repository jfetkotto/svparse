// lrm: 6.19.1
// expect: error
// kind: semantic
// error-line: 7
// The member after 3 would be 4, which does not fit two bits.
module m;
  typedef enum bit [1:0] { A = 3, B } e_t;
endmodule
