// lrm: A.3.2
// expect: error
// kind: syntax
// error-line: 6
module m;
  wire y; pullup (strong1,weak0,pull1) (y);
endmodule
