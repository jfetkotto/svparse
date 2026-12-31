// lrm: 6.3.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  wire (strong0, strong1) logic #1 a = 1,
    b;
  assign b = 0;
endmodule
