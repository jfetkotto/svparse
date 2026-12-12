// lrm: 9.3.2
// expect: error
// kind: syntax
// error-line: 6 7
module m;
  initial fork #1; join_all
endmodule
