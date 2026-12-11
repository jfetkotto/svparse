// lrm: 20.6.2
// expect: error
// kind: semantic
module m;
  localparam int N = $bits();
endmodule
