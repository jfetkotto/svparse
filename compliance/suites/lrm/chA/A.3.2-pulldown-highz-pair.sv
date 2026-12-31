// lrm: A.3.2
// expect: error
// kind: syntax
// error-line: 6
module m; wire a,b;
  pulldown (strong0,highz1) (a);
endmodule
