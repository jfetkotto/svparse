// lrm: 11.4.1
// expect: error
// kind: semantic
module m;
  localparam int P = 1;
  initial P += 1;
endmodule
