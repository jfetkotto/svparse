// lrm: A.3.2
// expect: error
// kind: syntax
// error-line: 6
module m; wire a,b;
  pullup (highz1) (a);
endmodule
