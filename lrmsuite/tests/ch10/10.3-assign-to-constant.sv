// lrm: 10.3
// expect: error
// kind: semantic
module m;
  parameter P = 1;
  assign P = 2;
endmodule
