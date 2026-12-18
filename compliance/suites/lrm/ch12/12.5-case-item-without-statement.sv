// lrm: 12.5
// expect: error
// kind: syntax
// error-line: 7
module m;
  int r, s;
  initial case (s) 0: endcase
endmodule
