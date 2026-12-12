// lrm: 6.19.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef enum bit [1:0] { A = 4 } e_t;
endmodule
