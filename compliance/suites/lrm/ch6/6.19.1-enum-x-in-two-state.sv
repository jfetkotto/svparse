// lrm: 6.19.1
// expect: error
// kind: semantic
// error-line: 7
// A 2-state base type cannot hold x.
module m;
  typedef enum bit [1:0] { U = 2'bx } e_t;
endmodule
