// lrm: 28.6
// expect: error
// kind: semantic
module m;
  wire y, d;
  bufif1 b (y, d);
endmodule
