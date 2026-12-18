// lrm: 12.8
// expect: error
// kind: semantic
// error-line: 6
module m;
  initial begin if (1) continue; end
endmodule
