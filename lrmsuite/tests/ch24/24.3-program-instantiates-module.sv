// lrm: 24.3
// expect: error
// kind: semantic
// error-line: 7
module m; endmodule
program p;
  m u ();
endprogram
