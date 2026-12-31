// lrm: A.2.2.2
// expect: error
// kind: syntax
// error-line: 6
module m; wire a,b;
  assign (weak0,strong0) b=1;
endmodule
