// lrm: 6.20.6
// expect: error
// kind: semantic
module m;
  const int C = 5;
  initial C = 6;
endmodule
