// lrm: 20.2
// expect: error
// kind: semantic
module m;
  initial $finish("x", 2, 3);
endmodule
