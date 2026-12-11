// lrm: 9.7
// expect: error
// kind: semantic
module m;
  process p;
  initial p.pause();
endmodule
