// lrm: 6.19.1
// expect: error
// kind: semantic
// error-line: 7
// A sized literal must have the size of the base type.
module m;
  typedef enum bit [1:0] { A = 3'b001 } e_t;
endmodule
