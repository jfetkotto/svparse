// lrm: 12.5
// expect: error
// kind: semantic
// error-line: 7
module m;
  int r, s;
  initial case (s) default: r = 0; default: r = 1; endcase
endmodule
