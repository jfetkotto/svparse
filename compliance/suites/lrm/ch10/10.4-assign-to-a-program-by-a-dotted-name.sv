// lrm: 10.4 24.3
// expect: error
// kind: semantic
// error-line: 8
module top;
  program p;
  endprogram
  initial top.p = 1;
endmodule
