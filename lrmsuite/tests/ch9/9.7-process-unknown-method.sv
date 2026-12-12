// lrm: 9.7
// expect: error
// kind: semantic
// error-line: 7
module m;
  process p;
  initial p.pause();
endmodule
