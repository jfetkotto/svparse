// lrm: 12.8
// expect: error
// kind: semantic
module m;
  initial begin if (1) continue; end
endmodule
