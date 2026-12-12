// lrm: 20.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  initial $finish("x", 2, 3);
endmodule
