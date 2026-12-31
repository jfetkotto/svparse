// lrm: A.2.2.2
// expect: error
// kind: syntax
// error-line: 6
module m;
  wire (strong1,weak0,pull1) b=1;
endmodule
