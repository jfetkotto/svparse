// lrm: 7.3.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  typedef union packed { logic [7:0] a; logic [3:0] b; } u_t;
endmodule
