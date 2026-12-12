// lrm: 20.6.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam int N = $bits();
endmodule
